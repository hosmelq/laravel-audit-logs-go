package auditlog_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"github.com/hosmelq/laravel-audit-logs-go/auditlogtest"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

func TestFakeRecordsForTheClientApplication(t *testing.T) {
	client := newApp(t, auditRoute(recordRequest))
	logs := auditlogtest.New(t, client)
	client.WithIP("192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()

	if err := auditlog.From(client.Context()).Event("document.closed").Record(client.Context()); err != nil {
		t.Fatal(err)
	}
	recorded := logs.Recorded()
	if len(recorded) != 2 || recorded[0].Event != "document.read" || recorded[1].Event != "document.closed" {
		t.Fatalf("unexpected recorded logs: %+v", recorded)
	}
	read := recorded[0]
	if read.RemoteIP == nil || *read.RemoteIP != "192.0.2.8" || read.UserAgent == nil || *read.UserAgent != "Reader/1" {
		t.Fatalf("missing request metadata: %+v", read)
	}
	client.AssertDatabaseEmpty("audit_logs")
}

type assertionReport struct {
	testing.TB
	failure string
	fatal   string
}

func (r *assertionReport) Errorf(format string, args ...any) {
	r.failure = fmt.Sprintf(format, args...)
}

func (r *assertionReport) Fatalf(format string, args ...any) {
	r.fatal = fmt.Sprintf(format, args...)
}

func TestFakeAssertions(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	service := auditlog.From(ctx)
	report := &assertionReport{TB: t}
	logs := auditlogtest.New(report, client)
	logs.AssertNothingRecorded()
	for _, tenant := range []string{"one", "two"} {
		if err := service.Event("document.read").Tenant(tenant).Record(ctx); err != nil {
			t.Fatal(err)
		}
	}
	isFirst := func(log auditlog.LogData) bool { return log.TenantID == "one" }
	isSecond := func(log auditlog.LogData) bool { return log.TenantID == "two" }
	logs.AssertRecorded("document.read")
	logs.AssertRecorded("document.read", isSecond)
	logs.AssertRecordedTimes("document.read", 2)
	logs.AssertNotRecorded("document.closed", isFirst)
	logs.AssertNotRecorded("document.read", isFirst, isSecond)
	if report.failure != "" {
		t.Fatal(report.failure)
	}

	for _, tc := range []struct {
		event string
		check func()
	}{
		{"document.read", logs.AssertNothingRecorded},
		{"document.read", func() { logs.AssertNotRecorded("document.read", isFirst) }},
		{"document.read", func() { logs.AssertRecorded("document.read", isFirst, isSecond) }},
		{"document.read", func() { logs.AssertRecordedTimes("document.read", 1) }},
		{"document.closed", func() { logs.AssertRecorded("document.closed", isFirst) }},
	} {
		report.failure = ""
		tc.check()
		if !strings.Contains(report.failure, tc.event) {
			t.Errorf("expected failure naming %q, got %q", tc.event, report.failure)
		}
	}
}

func TestFakeInstallationIsPerApplication(t *testing.T) {
	opts := laravel.Options{Config: laraveltest.Config(), Packages: []laravel.Package{auditlog.New()}}
	client := laraveltest.New(t, opts)
	original := auditlogtest.New(t, client)
	report := &assertionReport{TB: t}
	auditlogtest.New(report, client.WithHeader("Accept", "application/json"))
	if !strings.Contains(report.fatal, "auditlogtest.New") {
		t.Errorf("expected the second installation to fail, got %q", report.fatal)
	}
	other := auditlogtest.New(t, laraveltest.New(t, opts))
	if err := auditlog.From(client.Context()).Event("document.closed").Record(client.Context()); err != nil {
		t.Fatal(err)
	}
	original.AssertRecorded("document.closed")
	other.AssertNothingRecorded()
}

func TestFakeUsesRecordingRulesWithoutStorage(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{auditlog.New(func(cfg *auditlog.Config) {
			cfg.Actor = func(context.Context) (*auditlog.Identity, error) {
				return &auditlog.Identity{ID: "42", Type: "member"}, nil
			}
			cfg.Bucket = "security"
			cfg.Connection = "unconfigured"
			cfg.NewCorrelationID = func() string { return "operation-1" }
			cfg.RedactionMask = []string{"email"}
			cfg.Source = "worker"
			cfg.Tenant = func(context.Context) (string, error) { return "org_123", nil }
		})},
	})
	ctx := client.Context()
	service := auditlog.From(ctx)
	logs := auditlogtest.New(t, client)
	data, err := service.Event("document.created").Metadata(auditlog.Metadata{"email": "original"}).Prepare(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second := auditlog.LogData{Actor: auditlog.Identity{ID: "manual", Type: "user"}, Event: "document.closed", TenantID: "manual"}
	if err := service.Record(ctx, data, second); err != nil {
		t.Fatal(err)
	}
	logs.AssertRecordedInCorrelation("document.created", "document.closed")
	logs.AssertRecorded("document.created", func(log auditlog.LogData) bool {
		return log.Actor.ID == "42" && log.Bucket == "security" && log.CorrelationID != nil &&
			*log.CorrelationID == "operation-1" && log.ID == data.ID && log.Metadata["email"] == "[REDACTED]" &&
			log.OccurredAt.Equal(data.OccurredAt) && log.Source == "worker" && log.TenantID == "org_123"
	})
	logs.AssertRecorded("document.closed", func(log auditlog.LogData) bool {
		return log.Actor.ID == "manual" && log.TenantID == "manual" && log.ID != "" && !log.OccurredAt.IsZero()
	})
	if data.CorrelationID != nil || data.Metadata["email"] != "original" {
		t.Fatalf("recording changed the prepared data: %+v", data)
	}
	if err := service.Record(ctx, second, auditlog.LogData{}); err == nil {
		t.Fatal("recorded an invalid batch")
	}
	logs.AssertRecordedTimes("document.closed", 1)
}

func TestFakeCorrelationAssertions(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	service := auditlog.From(ctx)
	report := &assertionReport{TB: t}
	logs := auditlogtest.New(report, client)
	for _, tc := range []struct{ event, correlation string }{
		{"document.created", ""}, {"document.updated", ""}, {"document.created", "first"}, {"document.updated", "second"},
	} {
		if err := service.Event(tc.event).CorrelationID(tc.correlation).Record(ctx); err != nil {
			t.Fatal(err)
		}
	}
	logs.AssertRecordedInCorrelation("document.created", "document.updated")
	if !strings.Contains(report.failure, "document.created") || !strings.Contains(report.failure, "document.updated") {
		t.Fatalf("expected a failure naming both events, got %q", report.failure)
	}
	report.failure = ""
	logs.AssertRecordedInCorrelation()
	if report.failure == "" {
		t.Fatal("accepted a correlation assertion without events")
	}
	report.failure = ""
	if err := service.CorrelateWith(ctx, "first", func(ctx context.Context) error {
		return service.Event("document.updated").Record(ctx)
	}); err != nil {
		t.Fatal(err)
	}
	logs.AssertRecordedInCorrelation("document.created", "document.updated", "document.created")
	if report.failure != "" {
		t.Fatal(report.failure)
	}
}
