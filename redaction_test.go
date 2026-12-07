package auditlog_test

import (
	"maps"
	"reflect"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func TestRecordRedactsEventActorAndEveryTarget(t *testing.T) {
	ctx := newApp(t, laraveltest.Env(map[string]string{
		"AUDIT_LOG_REDACTION_EXCLUDE":     "123,token",
		"AUDIT_LOG_REDACTION_MASK":        "email,missing,token",
		"AUDIT_LOG_REDACTION_REPLACEMENT": "hidden",
	})).Context()
	input := auditlog.Metadata{"123": "secret", "Email": "public", "email": "private", "token": "secret"}
	pending := auditlog.From(ctx).Event("account.updated").ID("account").
		Actor(auditlog.Identity{ID: "actor", Metadata: input, Type: "user"}).
		Metadata(input).
		Target(auditlog.Identity{ID: "first", Metadata: input, Type: "user"}).
		Target(auditlog.Identity{ID: "second", Metadata: auditlog.Metadata{"token": "other"}, Type: "user"})
	original := maps.Clone(input)
	if err := pending.Record(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, "account")
	if err != nil {
		t.Fatal(err)
	}
	want := auditlog.Metadata{"Email": "public", "email": "hidden"}
	if len(row.Targets.V) != 2 {
		t.Fatalf("got %d targets, want 2", len(row.Targets.V))
	}
	for _, got := range []auditlog.Metadata{row.Metadata, row.Actor.Metadata, row.Targets.V[0].Metadata} {
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got metadata %v, want %v", got, want)
		}
	}
	if !reflect.DeepEqual(row.Targets.V[1].Metadata, auditlog.Metadata{}) {
		t.Errorf("got second target metadata %v, want empty object", row.Targets.V[1].Metadata)
	}
	if !reflect.DeepEqual(input, original) {
		t.Errorf("record changed input to %v, want %v", input, original)
	}
}

func TestRecordRedactsChangeAttributes(t *testing.T) {
	ctx := newApp(t, laraveltest.Env(map[string]string{
		"AUDIT_LOG_REDACTION_EXCLUDE": "token",
		"AUDIT_LOG_REDACTION_MASK":    "added,email,removed",
	})).Context()
	nested := map[string]any{"token": "public"}
	before := map[string]any{"email": "old", "removed": nil, "token": "old"}
	after := map[string]any{"added": false, "email": "new", "nested": nested, "token": "new"}
	if err := auditlog.From(ctx).Event("account.updated").ID("changes").Changes(before, after).Record(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, "changes")
	if err != nil {
		t.Fatal(err)
	}
	want := auditlog.AttributeChanges{
		After:  map[string]any{"added": "[REDACTED]", "email": "[REDACTED]", "nested": map[string]any{"token": "public"}},
		Before: map[string]any{"email": "[REDACTED]", "removed": "[REDACTED]"},
	}
	if row.AttributeChanges == nil || !reflect.DeepEqual(row.AttributeChanges.V, want) {
		t.Errorf("got changes %+v, want %+v", row.AttributeChanges, want)
	}
}

func TestRecordOmitsFullyExcludedChanges(t *testing.T) {
	ctx := newApp(t, laraveltest.Env(map[string]string{"AUDIT_LOG_REDACTION_EXCLUDE": "token"})).Context()
	if err := auditlog.From(ctx).Event("token.created").ID("excluded").Changes(nil, map[string]any{"token": "secret"}).Record(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, "excluded")
	if err != nil {
		t.Fatal(err)
	}
	if row.AttributeChanges != nil {
		t.Errorf("got changes %+v, want nil", row.AttributeChanges)
	}
}
