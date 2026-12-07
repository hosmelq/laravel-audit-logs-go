package auditlog_test

import (
	"errors"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
)

func TestRecordRejectsIncompleteIdentities(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	service := auditlog.From(ctx)
	for _, identity := range []auditlog.Identity{{Type: "document"}, {ID: "12"}} {
		for _, record := range []*auditlog.PendingLog{
			service.Event("document.shared").Actor(identity),
			service.Event("document.shared").Target(identity),
		} {
			var invalid *auditlog.InvalidIdentityError
			if err := record.Record(ctx); !errors.As(err, &invalid) {
				t.Errorf("recording identity %+v returned %v", identity, err)
			}
		}
	}
	client.AssertDatabaseEmpty("audit_logs")
}

func TestRecordRejectsNonScalarMetadata(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	service := auditlog.From(ctx)
	for _, value := range []any{[]string{"nested"}, map[string]any{"nested": 1}, struct{}{}, new(1)} {
		metadata := auditlog.Metadata{"details": value}
		identity := auditlog.Identity{ID: "12", Metadata: metadata, Type: "document"}
		for _, event := range []*auditlog.PendingLog{
			service.Event("document.shared").Metadata(metadata),
			service.Event("document.shared").Actor(identity),
			service.Event("document.shared").Target(identity),
		} {
			var invalid *auditlog.InvalidMetadataError
			if err := event.Record(ctx); !errors.As(err, &invalid) {
				t.Errorf("recording metadata with %T returned %v", value, err)
			}
		}
	}
	client.AssertDatabaseEmpty("audit_logs")
}
