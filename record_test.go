package auditlog_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/routing"
)

func TestRecordWithDefaults(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 30, 0, 123456789, time.UTC)
	client := newApp(t).TravelTo(now)
	ctx := client.Context()
	if err := auditlog.From(ctx).Event("document.published").Record(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Query[auditlog.Log]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	type defaults struct {
		Actor                                      auditlog.Identity
		Bucket, Description, Event, Source, Tenant string
		RemoteIP, UserAgent                        *string
	}
	got := defaults{
		Actor:       row.Actor,
		Bucket:      row.Bucket,
		Description: row.Description,
		Event:       row.Event,
		RemoteIP:    row.RemoteIP,
		Source:      row.Source,
		Tenant:      row.TenantID,
		UserAgent:   row.UserAgent,
	}
	want := defaults{
		Actor:  auditlog.Identity{ID: "system", Metadata: auditlog.Metadata{}, Name: new("System"), Type: "system"},
		Bucket: "application",
		Event:  "document.published",
		Source: "platform",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got defaults %+v, want %+v", got, want)
	}
	if row.AttributeChanges != nil || row.CorrelationID != nil || row.ExpiresAt != nil {
		t.Errorf("changes %v, correlation ID %v, expiry %v, want all nil", row.AttributeChanges, row.CorrelationID, row.ExpiresAt)
	}
	if !strings.HasPrefix(row.ID, "log_") || !routing.ULID(strings.TrimPrefix(row.ID, "log_")) {
		t.Errorf("invalid generated log ID %q", row.ID)
	}
	wantTime := now.Truncate(time.Microsecond)
	if !row.OccurredAt.Equal(wantTime) || !row.InsertedAt.Equal(wantTime) {
		t.Errorf("occurred %s, inserted %s, want %s", row.OccurredAt, row.InsertedAt, wantTime)
	}
	if row.Metadata == nil || row.Actor.Metadata == nil || row.Targets.V == nil || len(row.Metadata)+len(row.Actor.Metadata)+len(row.Targets.V) != 0 {
		t.Errorf("expected empty metadata objects and targets array: %+v", row)
	}
}

type member struct{ id, name string }

func (m member) AuditLogIdentity() auditlog.Identity {
	return auditlog.Identity{ID: m.id, Metadata: auditlog.Metadata{"admin": true}, Name: &m.name, Type: "member"}
}

func TestRecordExplicitAttributes(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 123456000, time.UTC)
	occurred := now.Add(-48 * time.Hour)
	client := newApp(t).TravelTo(now)
	ctx := client.Context()
	actor := member{"12", "Alex"}
	other := member{"34", "Sam"}
	doc := auditlog.Identity{ID: "doc-5", Type: "document"}
	err := auditlog.From(ctx).Event("document.shared").
		Tenant("team-3").Actor(other).Actor(actor).Target(doc).Target(other).
		Metadata(auditlog.Metadata{"count": 2, "expired": false, "ratio": 0.75, "until": nil, "visibility": "private"}).
		Description("Shared the minutes").Bucket("workspace").Source("import").
		ID("import-4").OccurredAt(occurred).Record(ctx)
	if err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, "import-4")
	if err != nil {
		t.Fatal(err)
	}
	if row.TenantID != "team-3" || row.Event != "document.shared" || row.Description != "Shared the minutes" ||
		row.Bucket != "workspace" || row.Source != "import" || !row.OccurredAt.Equal(occurred) || !row.InsertedAt.Equal(now) {
		t.Errorf("unexpected recorded attributes: %+v", row)
	}
	wantMetadata := auditlog.Metadata{"count": float64(2), "expired": false, "ratio": 0.75, "until": nil, "visibility": "private"}
	doc.Metadata = auditlog.Metadata{}
	if !reflect.DeepEqual(row.Metadata, wantMetadata) || !reflect.DeepEqual(row.Actor, actor.AuditLogIdentity()) ||
		!reflect.DeepEqual(row.Targets.V, []auditlog.Identity{doc, other.AuditLogIdentity()}) {
		t.Errorf("got metadata %+v, actor %+v, targets %+v", row.Metadata, row.Actor, row.Targets.V)
	}
}

func TestQueryFiltersEventAndTargetMetadata(t *testing.T) {
	ctx := newApp(t).Context()
	for _, visibility := range []string{"public", "private"} {
		target := auditlog.Identity{ID: "doc-5", Metadata: auditlog.Metadata{"visibility": visibility}, Type: "document"}
		err := auditlog.From(ctx).Event("document.shared").ID(visibility).Target(target).
			Metadata(auditlog.Metadata{"channel": "email"}).Record(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
	targetVisibility := "json_extract(targets, '$[0].metadata.visibility') = ?"
	if db.From(ctx).Dialect() == db.Postgres {
		targetVisibility = "targets->0->'metadata'->>'visibility' = ?"
	}
	logs, err := model.Query[auditlog.Log]().
		WhereEq("metadata->channel", "email").
		WhereRaw(targetVisibility, "private").
		Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].ID != "private" {
		t.Fatalf("got logs %+v", logs)
	}
}
