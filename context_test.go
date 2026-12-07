package auditlog_test

import (
	"context"
	"errors"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"go.laravel.com/auth"
	"go.laravel.com/db"
)

func TestResolversReadEachLogsContext(t *testing.T) {
	type tenantKey struct{}
	client := newApp(t, withConfig(func(cfg *auditlog.Config) {
		cfg.Actor = func(ctx context.Context) (*auditlog.Identity, error) {
			id := auth.ID(ctx)
			if id == "" {
				return nil, nil
			}
			return &auditlog.Identity{ID: id, Type: "user"}, nil
		}
		cfg.Tenant = func(ctx context.Context) (string, error) {
			id, _ := ctx.Value(tenantKey{}).(string)
			return id, nil
		}
	}))
	ctx := client.Context()
	event := auditlog.From(ctx).Event("document.read")
	log, err := event.Prepare(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if log.Actor.ID != "system" || log.Actor.Name == nil || *log.Actor.Name != "System" || log.Actor.Type != "system" || log.TenantID != "" {
		t.Fatalf("unexpected fallback actor %+v or tenant %q", log.Actor, log.TenantID)
	}
	for _, id := range []string{"first", "second"} {
		request := auth.WithUser(context.WithValue(ctx, tenantKey{}, id), &user{id: id})
		if err := event.Record(request); err != nil {
			t.Fatal(err)
		}
		client.AssertDatabaseHas("audit_logs", db.Values{"actor_id": id, "actor_type": "user", "tenant_id": id})
	}
}

type user struct{ id string }

func (u user) AuthIdentifier() string  { return u.id }
func (user) AuthPassword() string      { return "" }
func (user) AuthRememberToken() string { return "" }

func TestExplicitValuesSkipResolvers(t *testing.T) {
	var actors, tenants int
	client := newApp(t, withConfig(func(cfg *auditlog.Config) {
		cfg.Actor = func(context.Context) (*auditlog.Identity, error) {
			actors++
			return &auditlog.Identity{ID: "resolved", Type: "user"}, nil
		}
		cfg.Tenant = func(context.Context) (string, error) {
			tenants++
			return "resolved", nil
		}
	}))
	ctx := client.Context()
	service := auditlog.From(ctx)
	if err := service.Event("manual").Actor(member{"manual", "Sam"}).Record(ctx); err != nil {
		t.Fatal(err)
	}
	if err := service.Event("global").Tenant("").Record(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"actor_id": "manual", "event": "manual", "tenant_id": "resolved"})
	client.AssertDatabaseHas("audit_logs", db.Values{"actor_id": "resolved", "event": "global", "tenant_id": ""})
	if actors != 1 || tenants != 1 {
		t.Errorf("resolver calls: actor %d, tenant %d, want one each", actors, tenants)
	}
}

func TestResolverErrorsReachPrepareAndRecord(t *testing.T) {
	failure := errors.New("context lookup failed")
	for _, field := range []string{"actor", "tenant"} {
		t.Run(field, func(t *testing.T) {
			client := newApp(t, withConfig(func(cfg *auditlog.Config) {
				if field == "actor" {
					cfg.Actor = func(context.Context) (*auditlog.Identity, error) { return nil, failure }
				} else {
					cfg.Tenant = func(context.Context) (string, error) { return "", failure }
				}
			}))
			ctx := client.Context()
			event := auditlog.From(ctx).Event("document.read")
			if _, err := event.Prepare(ctx); !errors.Is(err, failure) {
				t.Errorf("Prepare error = %v, want %v", err, failure)
			}
			if err := event.Record(ctx); !errors.Is(err, failure) {
				t.Errorf("Record error = %v, want %v", err, failure)
			}
			client.AssertDatabaseEmpty("audit_logs")
		})
	}
}
