package auditlog_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
)

func TestRecordHandBuiltLog(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	client := newApp(t, withConfig(func(cfg *auditlog.Config) {
		cfg.Actor = func(context.Context) (*auditlog.Identity, error) { return nil, errors.New("unexpected actor lookup") }
		cfg.Tenant = func(context.Context) (string, error) { return "", errors.New("unexpected tenant lookup") }
	})).TravelTo(now)
	ctx := client.Context()
	data := auditlog.LogData{
		Actor:            auditlog.Identity{ID: "42", Type: "member"},
		AttributeChanges: &auditlog.AttributeChanges{},
	}
	if err := auditlog.From(ctx).Record(ctx, data); err != nil {
		t.Fatal(err)
	}
	row, err := model.Query[auditlog.Log]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if row.Actor.ID != "42" || row.Actor.Type != "member" || row.Event != "" || row.Bucket != "" || row.Source != "" || row.TenantID != "" || row.AttributeChanges != nil {
		t.Errorf("unexpected hand-built attributes: %+v", row)
	}
	if !strings.HasPrefix(row.ID, "log_") || !routing.ULID(strings.TrimPrefix(row.ID, "log_")) || !row.OccurredAt.Equal(now) {
		t.Errorf("generated ID %q, occurred at %s", row.ID, row.OccurredAt)
	}
}

func TestFailedBatchRollsBackEarlierChunks(t *testing.T) {
	var inserts int
	client := newApp(t, laraveltest.Env(map[string]string{"AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE": "2"}),
		laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) {
			opts.QueryListener = func(_ context.Context, query db.ExecutedQuery) {
				if strings.HasPrefix(strings.ToLower(query.SQL), "insert into") && strings.Contains(query.SQL, "audit_logs") {
					inserts++
				}
			}
		}))
	ctx := client.Context()
	actor := auditlog.Identity{ID: "42", Type: "member"}
	err := auditlog.From(ctx).Record(ctx,
		auditlog.LogData{Actor: actor, ID: "first"},
		auditlog.LogData{Actor: actor, ID: "second"},
		auditlog.LogData{Actor: actor, ID: "first"},
	)
	if err == nil {
		t.Fatal("duplicate ID in the second chunk was accepted")
	}
	if inserts != 1 {
		t.Errorf("successful inserts = %d, want one before the duplicate", inserts)
	}
	client.AssertDatabaseEmpty("audit_logs")
}

func TestBatchCorrelation(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE": "1"}))
	ctx := client.Context()
	service := auditlog.From(ctx)
	explicit, err := service.Event("imported").CorrelationID(" imported-1 ").Prepare(ctx)
	if err != nil {
		t.Fatal(err)
	}
	blank, err := service.Event("published").CorrelationID(" \t").Prepare(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if blank.CorrelationID != nil {
		t.Fatal("blank correlation ID survived preparation")
	}
	logs := []auditlog.LogData{
		explicit, blank, {Actor: explicit.Actor, CorrelationID: new(" "), ID: "sent"},
	}
	if err := service.Record(ctx, logs...); err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, blank.ID)
	if err != nil {
		t.Fatal(err)
	}
	if row.CorrelationID == nil || !strings.HasPrefix(*row.CorrelationID, "cor_") || !routing.ULID(strings.TrimPrefix(*row.CorrelationID, "cor_")) {
		t.Fatalf("invalid generated correlation ID: %v", row.CorrelationID)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"correlation_id": *row.CorrelationID, "id": "sent"})
	client.AssertDatabaseHas("audit_logs", db.Values{"correlation_id": " imported-1 ", "id": explicit.ID})
	if logs[1].CorrelationID != nil || *logs[2].CorrelationID != " " {
		t.Fatal("recording changed the caller's correlation IDs")
	}
	if err := service.Event("individual").CorrelationID("\t").Record(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"correlation_id": nil, "event": "individual"})
}

func TestBatchRejectsInvalidLogData(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{"AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE": "1"}))
	ctx := client.Context()
	valid := auditlog.LogData{Actor: auditlog.Identity{ID: "a", Type: "user"}}
	for _, tc := range []struct {
		name string
		data auditlog.LogData
	}{
		{"actor", auditlog.LogData{}},
		{"change encoding", auditlog.LogData{Actor: valid.Actor, AttributeChanges: &auditlog.AttributeChanges{After: map[string]any{"invalid": make(chan int)}}}},
		{"metadata", auditlog.LogData{Actor: valid.Actor, Metadata: auditlog.Metadata{"nested": []string{"value"}}}},
		{"target", auditlog.LogData{Actor: valid.Actor, Targets: []auditlog.Identity{{Type: "document"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := auditlog.From(ctx).Record(ctx, valid, tc.data); err == nil {
				t.Errorf("invalid %s was accepted", tc.name)
			}
			client.AssertDatabaseEmpty("audit_logs")
		})
	}
}
