package auditlog_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"
	"go.laravel.com/str"
)

func storageApp(t *testing.T, primary, archive, table, connection string) *laraveltest.Client {
	t.Helper()
	cfg := laraveltest.Config()
	cfg.Database.URL = primary
	cfg.Database.Connections = map[string]config.Connection{"archive": {URL: archive}}
	return laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Drivers:  []db.Driver{mysql.Driver, postgres.Driver, sqlite.Driver},
		Packages: []laravel.Package{auditlog.New()},
	}, laraveltest.Env(map[string]string{
		"AUDIT_LOG_STORAGE_CONNECTION": connection,
		"AUDIT_LOG_STORAGE_TABLE":      table,
	}))
}

func assertTable(t *testing.T, ctx context.Context, table string, want bool) {
	t.Helper()
	exists, err := schema.HasTable(ctx, table)
	if err != nil || exists != want {
		t.Fatalf("HasTable(%q) = %t, %v; want %t", table, exists, err, want)
	}
}

func TestConfiguredStorage(t *testing.T) {
	archive := os.Getenv("DATABASE_URL")
	if archive == "" {
		archive = "sqlite::memory:"
	}
	table := "history_" + str.Random(10)
	client := storageApp(t, "sqlite::memory:", archive, table, "archive")
	ctx := client.Context()
	target := db.Connection(ctx, "archive")
	defer func() {
		if err := schema.DropIfExists(target, table); err != nil {
			t.Error(err)
		}
	}()
	client.Command("migrate").AssertSuccessful()
	client.AssertDatabaseHas("migrations", db.Values{"migration": "2026_12_07_000000_create_audit_logs_table"})
	assertTable(t, ctx, table, false)
	assertTable(t, target, table, true)
	if err := auditlog.From(ctx).Event("document.archived").Record(ctx); err != nil {
		t.Fatal(err)
	}
	client.OnConnection("archive").AssertDatabaseHas(table, db.Values{"event": "document.archived"})
}

func TestMigrationFollowsSelectedConnection(t *testing.T) {
	client := storageApp(t, "sqlite::memory:", "sqlite::memory:", "history", "")
	client.Command("migrate --database archive").AssertSuccessful()
	assertTable(t, client.Context(), "history", false)
	assertTable(t, db.Connection(client.Context(), "archive"), "history", true)
}

func TestMigrationOnTwoConnectionsToTheSameSQLiteFile(t *testing.T) {
	url := "sqlite:" + filepath.Join(t.TempDir(), "app.db")
	client := storageApp(t, url, url, "history", "archive")
	client.Command("migrate").AssertSuccessful()
	assertTable(t, client.Context(), "history", true)
}
