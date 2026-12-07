package auditlog_test

import (
	"os"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func newApp(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "sqlite::memory:"
	}
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{"DATABASE_URL": url}),
		laraveltest.RefreshDatabase,
	}, with...)
	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{mysql.Driver, postgres.Driver, sqlite.Driver},
		Packages: []laravel.Package{auditlog.New()},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/host", func(r *web.Request) *web.Response {
				return web.Text("ok")
			})
		}},
	}, with...)
}
