package auditlog_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func auditRoute(handler web.Handler) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
			m.Proxies = []string{"10.0.0.0/8"}
		}
		options.Routes.Web = func(route *routing.Router, _ *config.Config) {
			route.Get("/audit", handler)
		}
	})
}

func recordRequest(r *web.Request) *web.Response {
	if err := auditlog.From(r).Event("document.read").Record(r); err != nil {
		return web.Fail(err)
	}
	return web.Text("ok")
}

func TestRequestMetadata(t *testing.T) {
	client := newApp(t, auditRoute(recordRequest))
	client.WithIP("10.0.0.1").WithHeader("X-Forwarded-For", "192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"remote_ip": "192.0.2.8", "user_agent": "Reader/1"})

	client.WithIP("198.51.100.9").WithHeader("X-Forwarded-For", "192.0.2.8").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"remote_ip": "198.51.100.9", "user_agent": nil})
}

func TestCaptureFlags(t *testing.T) {
	for _, tt := range []struct {
		flag string
		want db.Values
	}{
		{"AUDIT_LOG_REQUEST_CAPTURE_REMOTE_IP", db.Values{"remote_ip": nil, "user_agent": "Reader/1"}},
		{"AUDIT_LOG_REQUEST_CAPTURE_USER_AGENT", db.Values{"remote_ip": "192.0.2.8", "user_agent": nil}},
	} {
		t.Run(tt.flag, func(t *testing.T) {
			client := newApp(t, auditRoute(recordRequest), laraveltest.Env(map[string]string{tt.flag: "false"}))
			client.WithIP("192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()
			client.AssertDatabaseHas("audit_logs", tt.want)
		})
	}
}

func TestExplicitRequestMetadata(t *testing.T) {
	client := newApp(t, auditRoute(func(r *web.Request) *web.Response {
		service := auditlog.From(r)
		for _, event := range []*auditlog.PendingLog{
			service.Event("import.ip").RemoteIP("198.51.100.7"),
			service.Event("import.agent").UserAgent(""),
			service.Event("password.reset").WithoutRequestMetadata().RemoteIP("198.51.100.7").UserAgent("Importer/1"),
		} {
			if err := event.Record(r); err != nil {
				return web.Fail(err)
			}
		}
		return web.Text("ok")
	}))
	client.WithIP("192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "import.ip", "remote_ip": "198.51.100.7", "user_agent": "Reader/1"})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "import.agent", "remote_ip": "192.0.2.8", "user_agent": ""})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "password.reset", "remote_ip": nil, "user_agent": nil})
}

func TestExplicitRequestMetadataWithCaptureDisabled(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{
		"AUDIT_LOG_REQUEST_CAPTURE_REMOTE_IP":  "false",
		"AUDIT_LOG_REQUEST_CAPTURE_USER_AGENT": "false",
	}), auditRoute(func(r *web.Request) *web.Response {
		if err := auditlog.From(r).Event("import").RemoteIP("198.51.100.7").UserAgent("Importer/1").Record(r); err != nil {
			return web.Fail(err)
		}
		return recordRequest(r)
	}))
	client.WithIP("192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "import", "remote_ip": "198.51.100.7", "user_agent": "Importer/1"})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "document.read", "remote_ip": nil, "user_agent": nil})
}

func TestApplicationCanRemoveRequestMetadataMiddleware(t *testing.T) {
	client := newApp(t, auditRoute(recordRequest), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
			m.Remove(auditlog.CaptureRequestMetadata{})
		}
	}))
	client.WithIP("192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"remote_ip": nil, "user_agent": nil})
}

type auditCommand struct{}

func (auditCommand) Name() string        { return "audit:example" }
func (auditCommand) Description() string { return "Record a command event" }
func (auditCommand) Run(ctx context.Context, _ *console.Console) error {
	return auditlog.From(ctx).Event("command").Record(ctx)
}

type auditJob struct{ Event string }

func (job auditJob) Handle(ctx context.Context) error {
	return auditlog.From(ctx).Event(job.Event).Record(ctx)
}

func TestRequestMetadataInJobsAndCommands(t *testing.T) {
	client := newApp(t, laraveltest.Queue("database"), laraveltest.OptionFunc(func(t testing.TB, options *laravel.Options) {
		// RefreshDatabase migrates each server database copy only once per test binary.
		database, err := url.Parse(options.Config.Database.URL)
		if err != nil {
			t.Fatal(err)
		}
		if database.Scheme != "sqlite" {
			database.Path += "_queue"
			options.Config.Database.URL = database.String()
		}
		options.Commands = []laravel.Command{auditCommand{}}
		options.Jobs = []any{auditJob{}}
		options.Migrations = []db.Migration{{Name: "create_jobs", Run: queue.CreateTables}}
	}), auditRoute(func(r *web.Request) *web.Response {
		if err := queue.DispatchSync(r, auditJob{Event: "sync"}); err != nil {
			return web.Fail(err)
		}
		if _, err := queue.Dispatch(r, auditJob{Event: "worker"}); err != nil {
			return web.Fail(err)
		}
		return web.Text("ok")
	}))
	client.WithIP("192.0.2.8").WithHeader("User-Agent", "Reader/1").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "sync", "remote_ip": "192.0.2.8", "user_agent": "Reader/1"})
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "worker", "remote_ip": nil, "user_agent": nil})
	client.Command("audit:example").AssertSuccessful()
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "command", "remote_ip": nil, "user_agent": nil})
}

func TestRecordLaterPreservesPreparedRequestMetadata(t *testing.T) {
	var prepared, private auditlog.LogData
	client := newApp(t, auditRoute(func(r *web.Request) *web.Response {
		service := auditlog.From(r)
		if r.URL.Query().Get("prepare") == "1" {
			var err error
			prepared, err = service.Event("prepared").Prepare(r)
			if err != nil {
				return web.Fail(err)
			}
			private, err = service.Event("private").WithoutRequestMetadata().Prepare(r)
			if err != nil {
				return web.Fail(err)
			}
			return web.Text("prepared")
		}
		err := service.Record(r, prepared, private,
			auditlog.LogData{Actor: prepared.Actor, Event: "direct"},
			auditlog.LogData{Actor: prepared.Actor, Event: "direct.private", RemoteIP: new("192.0.2.3"), UserAgent: new("Explicit"), WithoutRequestMetadata: true},
		)
		if err != nil {
			return web.Fail(err)
		}
		return web.Text("recorded")
	})).FreezeSecond()
	when := client.Now()
	client.WithIP("192.0.2.1").WithHeader("User-Agent", "First").Get("/audit?prepare=1").AssertOK()
	client.AssertDatabaseEmpty("audit_logs")
	if prepared.ID == "" || !prepared.OccurredAt.Equal(when) || prepared.RemoteIP == nil || *prepared.RemoteIP != "192.0.2.1" || prepared.UserAgent == nil || *prepared.UserAgent != "First" {
		t.Fatalf("unexpected prepared event: %+v", prepared)
	}
	client.Travel(time.Hour).WithIP("192.0.2.2").WithHeader("User-Agent", "Next").Get("/audit").AssertOK()
	client.AssertDatabaseHas("audit_logs", db.Values{"id": prepared.ID, "inserted_at": client.Now(), "occurred_at": when, "remote_ip": "192.0.2.1", "user_agent": "First"})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "direct", "remote_ip": "192.0.2.2", "user_agent": "Next"})
	client.AssertDatabaseHas("audit_logs", db.Values{"event": "direct.private", "remote_ip": nil, "user_agent": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"id": private.ID, "remote_ip": nil, "user_agent": nil})
}
