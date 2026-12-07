// Package auditlog records structured audit events in Laravel Go applications.
package auditlog

import (
	"context"

	"github.com/hosmelq/laravel-audit-logs-go/internal/fake"
	"github.com/hosmelq/laravel-audit-logs-go/internal/migrations"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/str"
)

// Service records events for an application.
type Service struct {
	config Config
	fake   fake.Slot[LogData]
}

// Package registers audit logging with a Laravel application.
type Package struct {
	configure []func(*Config)
}

// New returns the package for laravel.Options.Packages.
func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

// Register installs the service, middleware, migration, and prune command.
func (p *Package) Register(app *laravel.Registrar) error {
	cfg := readConfig(app.Env())
	for _, change := range p.configure {
		change(&cfg)
	}
	if err := cfg.validate(); err != nil {
		return err
	}
	if cfg.NewCorrelationID == nil {
		cfg.NewCorrelationID = func() string { return "cor_" + str.ULID() }
	}
	if cfg.NewLogID == nil {
		cfg.NewLogID = func() string { return "log_" + str.ULID() }
	}
	if cfg.CaptureRemoteIP || cfg.CaptureUserAgent {
		app.Middleware(func(m *laravel.Middleware) {
			m.Global.Append(CaptureRequestMetadata{remoteIP: cfg.CaptureRemoteIP, userAgent: cfg.CaptureUserAgent})
		})
	}
	app.Migrations(migrations.CreateAuditLogs(cfg.Table, cfg.Connection))
	service := &Service{config: cfg}
	app.Commands(pruneCommand{service: service})
	app.Services(service)
	app.Services(&service.fake)
	return nil
}

// From returns the service installed in the application carried by ctx.
func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

// storage returns ctx on the configured connection, keeping any transaction
// the caller's context already holds on it.
func (s *Service) storage(ctx context.Context) context.Context {
	if connection := s.config.Connection; connection != "" {
		return db.From(db.Connection(ctx, connection)).Within(ctx).Context(ctx)
	}
	return ctx
}
