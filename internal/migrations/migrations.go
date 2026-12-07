// Package migrations defines the audit log schema.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// CreateAuditLogs creates the audit log table on the selected connection.
func CreateAuditLogs(name, connection string) db.Migration {
	return db.Migration{
		Name:          "2026_12_07_000000_create_audit_logs_table",
		NoTransaction: connection != "",
		Run: func(ctx context.Context) error {
			if connection != "" {
				ctx = db.Connection(ctx, connection)
			}
			return schema.Create(ctx, name, defineAuditLogs)
		},
	}
}

func defineAuditLogs(table *schema.Blueprint) {
	table.String("id").Primary()
	table.String("actor_id").Index()
	table.JSON("actor_metadata")
	table.String("actor_name").Nullable()
	table.String("actor_type").Index()
	table.JSON("attribute_changes").Nullable()
	table.String("bucket").Default("application")
	table.String("correlation_id").Nullable().Index()
	table.Text("description")
	table.String("event").Index()
	table.Timestamp("expires_at").Nullable().Index()
	table.Timestamp("inserted_at").Index()
	table.JSON("metadata")
	table.Timestamp("occurred_at").Index()
	table.String("remote_ip").Nullable()
	table.String("source").Default("platform")
	table.JSON("targets")
	table.String("tenant_id")
	table.Text("user_agent").Nullable()
	table.Index("tenant_id", "bucket", "occurred_at", "id")
}
