package auditlog_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/routing"
)

func TestNestedCorrelationScopes(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	service := auditlog.From(ctx)
	failure := errors.New("operation failed")
	err := service.CorrelateWith(ctx, "outer", func(outer context.Context) error {
		if err := service.Event("before").Record(outer); err != nil {
			return err
		}
		err := service.CorrelateWith(outer, "inner", func(inner context.Context) error {
			if err := service.CorrelateWith(inner, "\t ", func(ctx context.Context) error {
				return service.Record(ctx,
					auditlog.LogData{Actor: auditlog.Identity{ID: "a", Type: "user"}, Event: "nested"},
					auditlog.LogData{Actor: auditlog.Identity{ID: "a", Type: "user"}, CorrelationID: new("custom"), Event: "explicit"},
				)
			}); err != nil {
				return err
			}
			return failure
		})
		if !errors.Is(err, failure) {
			t.Fatalf("inner scope returned %v", err)
		}
		if err := service.Event("after").Record(outer); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("outer scope returned %v", err)
	}
	if err := service.Event("outside").Record(ctx); err != nil {
		t.Fatal(err)
	}
	for _, row := range []db.Values{
		{"correlation_id": "outer", "event": "before"},
		{"correlation_id": "inner", "event": "nested"},
		{"correlation_id": "custom", "event": "explicit"},
		{"correlation_id": "outer", "event": "after"},
		{"correlation_id": nil, "event": "outside"},
	} {
		client.AssertDatabaseHas("audit_logs", row)
	}
}

func TestApplicationIDGenerators(t *testing.T) {
	var correlations, logs int
	client := newApp(t, withConfig(func(cfg *auditlog.Config) {
		cfg.NewCorrelationID = func() string {
			correlations++
			return fmt.Sprintf("group-%d", correlations)
		}
		cfg.NewLogID = func() string {
			logs++
			return fmt.Sprintf("entry-%d", logs)
		}
	}))
	ctx := client.Context()
	service := auditlog.From(ctx)
	prepared, err := service.Event("first").Prepare(ctx)
	if err != nil || prepared.ID != "entry-1" {
		t.Fatalf("Prepare ID = %q, err = %v", prepared.ID, err)
	}
	handBuilt := auditlog.LogData{Actor: prepared.Actor, Event: "second"}
	if err := service.Record(ctx, prepared, handBuilt); err != nil {
		t.Fatal(err)
	}
	if err := service.Correlate(ctx, func(ctx context.Context) error {
		return service.Event("third").ID("manual").Record(ctx)
	}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"correlation_id": "group-1", "id": "entry-1"})
	client.AssertDatabaseHas("audit_logs", db.Values{"correlation_id": "group-1", "id": "entry-2"})
	client.AssertDatabaseHas("audit_logs", db.Values{"correlation_id": "group-2", "id": "manual"})
}

func TestCorrelateSharesAGeneratedIDAcrossRecords(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	service := auditlog.From(ctx)
	if err := service.Correlate(ctx, func(ctx context.Context) error {
		if err := service.Event("document.published").ID("published").Record(ctx); err != nil {
			return err
		}
		return service.Event("notification.sent").ID("notified").Record(ctx)
	}); err != nil {
		t.Fatal(err)
	}
	published, err := model.Find[auditlog.Log](ctx, "published")
	if err != nil {
		t.Fatal(err)
	}
	notified, err := model.Find[auditlog.Log](ctx, "notified")
	if err != nil {
		t.Fatal(err)
	}
	id := published.CorrelationID
	if id == nil || !strings.HasPrefix(*id, "cor_") || !routing.ULID(strings.TrimPrefix(*id, "cor_")) {
		t.Fatalf("correlation ID = %v, want cor_ and a ULID", id)
	}
	if notified.CorrelationID == nil || *notified.CorrelationID != *id {
		t.Errorf("notification correlation ID = %v, want %s", notified.CorrelationID, *id)
	}
}
