package auditlog_test

import (
	"reflect"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"go.laravel.com/model"
)

func TestRecordAttributeChanges(t *testing.T) {
	ctx := newApp(t).Context()
	nestedBefore := map[string]any{"enabled": false, "tags": []any{"draft"}}
	nestedAfter := map[string]any{"enabled": true, "tags": []any{"draft"}}
	before := map[string]any{
		"active": 0, "count": 1, "name": "", "price": 1, "rank": int64(5), "removed": nil,
		"settings": nestedBefore, "tags": []string{"a"}, "visibility": "private",
	}
	after := map[string]any{
		"active": false, "added": nil, "count": "1", "name": nil, "price": 1.0, "rank": 5,
		"settings": nestedAfter, "tags": []any{"a"}, "visibility": "private",
	}
	if err := auditlog.From(ctx).Event("document.updated").ID("changed").Changes(before, after).Record(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, "changed")
	if err != nil {
		t.Fatal(err)
	}
	want := auditlog.AttributeChanges{
		After: map[string]any{
			"active": false, "added": nil, "count": "1", "name": nil, "price": 1.0, "settings": nestedAfter,
		},
		Before: map[string]any{
			"active": 0.0, "count": 1.0, "name": "", "price": 1.0, "removed": nil, "settings": nestedBefore,
		},
	}
	if row.AttributeChanges == nil || !reflect.DeepEqual(row.AttributeChanges.V, want) {
		t.Errorf("got changes %+v, want %+v", row.AttributeChanges, want)
	}
}

func TestRecordUnchangedSnapshots(t *testing.T) {
	ctx := newApp(t).Context()
	before := map[string]any{"optional": nil, "tags": []string{"draft"}}
	after := map[string]any{"optional": nil, "tags": []string{"draft"}}
	if err := auditlog.From(ctx).Event("document.saved").ID("unchanged").Changes(before, after).Record(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Find[auditlog.Log](ctx, "unchanged")
	if err != nil {
		t.Fatal(err)
	}
	if row.AttributeChanges != nil {
		t.Errorf("got changes %+v, want nil", row.AttributeChanges)
	}
}
