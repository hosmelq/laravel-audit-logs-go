package auditlog_test

import (
	"os"
	"strconv"
	"testing"
	"time"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/str"
)

func TestRetentionUsesOccurrenceTime(t *testing.T) {
	occurred := time.Date(2026, 2, 28, 15, 30, 0, 123456000, time.UTC)
	for _, days := range []int{0, 2} {
		t.Run(strconv.Itoa(days), func(t *testing.T) {
			client := newApp(t, laraveltest.Env(map[string]string{"AUDIT_LOG_RETENTION_DAYS": strconv.Itoa(days)}))
			ctx := client.Context()
			if err := auditlog.From(ctx).Event("document.archived").OccurredAt(occurred).Record(ctx); err != nil {
				t.Fatal(err)
			}
			row, err := model.Query[auditlog.Log]().First(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if want := occurred.AddDate(0, 0, days); row.ExpiresAt == nil || !row.ExpiresAt.Equal(want) {
				t.Errorf("expires_at = %v, want %v", row.ExpiresAt, want)
			}
		})
	}
}

func TestPruneConfiguredStorage(t *testing.T) {
	archive := os.Getenv("DATABASE_URL")
	if archive == "" {
		archive = "sqlite::memory:"
	}
	table := "history_" + str.Random(10)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	client := storageApp(t, "sqlite::memory:", archive, table, "archive").TravelTo(now)
	ctx := client.Context()
	target := db.Connection(ctx, "archive")
	defer func() {
		if err := schema.DropIfExists(target, table); err != nil {
			t.Error(err)
		}
	}()
	client.Command("migrate").AssertSuccessful()
	for _, event := range []string{"expired", "boundary", "future", "permanent"} {
		if err := auditlog.From(ctx).Event(event).Record(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for range 100 {
		if err := auditlog.From(ctx).Event("expired").Record(ctx); err != nil {
			t.Fatal(err)
		}
	}
	for event, expiry := range map[string]time.Time{"expired": now.Add(-time.Hour), "boundary": now, "future": now.Add(time.Hour)} {
		if _, err := db.Table(table).WhereEq("event", event).Update(target, db.Values{"expires_at": expiry}); err != nil {
			t.Fatal(err)
		}
	}
	client.Command("audit-log:prune").AssertSuccessful().AssertOutputContains("Deleted 102 audit logs.")
	client.OnConnection("archive").AssertDatabaseCount(table, 2).
		AssertDatabaseHas(table, db.Values{"event": "future"}).
		AssertDatabaseHas(table, db.Values{"event": "permanent"})
	client.Command("audit-log:prune").AssertSuccessful().AssertOutputContains("Deleted 0 audit logs.")
}
