package auditlog_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/schema"
)

func TestMigrationCreatesAuditSchema(t *testing.T) {
	ctx := newApp(t).Context()
	columns, err := schema.Columns(ctx, "audit_logs")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, column := range columns {
		names = append(names, column.Name)
	}
	slices.Sort(names)
	want := strings.Fields("actor_id actor_metadata actor_name actor_type attribute_changes bucket correlation_id description event expires_at id inserted_at metadata occurred_at remote_ip source targets tenant_id user_agent")
	if !slices.Equal(names, want) {
		t.Errorf("columns = %v, want %v", names, want)
	}

	indexes, err := schema.Indexes(ctx, "audit_logs")
	if err != nil {
		t.Fatal(err)
	}
	var indexed []string
	for _, index := range indexes {
		if index.Primary {
			if !slices.Equal(index.Columns, []string{"id"}) {
				t.Errorf("primary key = %v", index.Columns)
			}
			continue
		}
		indexed = append(indexed, strings.Join(index.Columns, ","))
	}
	slices.Sort(indexed)
	want = strings.Fields("actor_id actor_type correlation_id event expires_at inserted_at occurred_at tenant_id,bucket,occurred_at,id")
	if len(indexes) != len(want)+1 || !slices.Equal(indexed, want) {
		t.Errorf("indexes = %+v", indexes)
	}
}
