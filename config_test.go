package auditlog_test

import (
	"reflect"
	"strings"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

func withConfig(change func(*auditlog.Config)) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, opts *laravel.Options) {
		opts.Packages = []laravel.Package{auditlog.New(change)}
	})
}

func TestEnvironmentConfiguresPackageBeforeCallbacks(t *testing.T) {
	var read auditlog.Config
	client := newApp(t, laraveltest.Env(map[string]string{
		"AUDIT_LOG_DEFAULTS_BUCKET":            "security",
		"AUDIT_LOG_DEFAULTS_SOURCE":            "worker",
		"AUDIT_LOG_REDACTION_EXCLUDE":          "token,password",
		"AUDIT_LOG_REDACTION_MASK":             "address,phone",
		"AUDIT_LOG_REDACTION_REPLACEMENT":      "***",
		"AUDIT_LOG_REQUEST_CAPTURE_REMOTE_IP":  "false",
		"AUDIT_LOG_REQUEST_CAPTURE_USER_AGENT": "false",
		"AUDIT_LOG_RETENTION_DAYS":             "0",
		"AUDIT_LOG_STORAGE_CONNECTION":         "archive",
		"AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE":  "10",
		"AUDIT_LOG_STORAGE_TABLE":              "history",
	}), withConfig(func(cfg *auditlog.Config) {
		read = *cfg
		cfg.Bucket = "operations"
		// This application uses the default database for its test transaction.
		cfg.Connection = ""
		cfg.Table = "audit_logs"
	}))
	want := auditlog.Config{
		Bucket:               "security",
		ChunkSize:            10,
		Connection:           "archive",
		RedactionExclude:     []string{"token", "password"},
		RedactionMask:        []string{"address", "phone"},
		RedactionReplacement: "***",
		RetentionDays:        new(0),
		Source:               "worker",
		Table:                "history",
	}
	if !reflect.DeepEqual(read, want) {
		t.Fatalf("read %+v, want %+v", read, want)
	}

	ctx := client.Context()
	if err := auditlog.From(ctx).Event("task.completed").Record(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"bucket": "operations", "event": "task.completed", "source": "worker"})
}

func TestDefaultConfiguration(t *testing.T) {
	var got auditlog.Config
	newApp(t, withConfig(func(cfg *auditlog.Config) { got = *cfg }))
	want := auditlog.Config{
		Bucket:               "application",
		CaptureRemoteIP:      true,
		CaptureUserAgent:     true,
		ChunkSize:            500,
		RedactionReplacement: "[REDACTED]",
		Source:               "platform",
		Table:                "audit_logs",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got configuration %+v, want %+v", got, want)
	}
}

func TestInvalidConfigurationStopsStartup(t *testing.T) {
	for _, tt := range []struct{ key, value string }{
		{"AUDIT_LOG_REQUEST_CAPTURE_REMOTE_IP", "perhaps"},
		{"AUDIT_LOG_REQUEST_CAPTURE_USER_AGENT", "sometimes"},
		{"AUDIT_LOG_RETENTION_DAYS", "-1"},
		{"AUDIT_LOG_RETENTION_DAYS", "1.5"},
		{"AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE", "0"},
		{"AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE", "many"},
	} {
		t.Run(tt.key+"="+tt.value, func(t *testing.T) {
			assertStartupError(t, config.NewEnv(map[string]string{tt.key: tt.value}), auditlog.New(), tt.key)
		})
	}
}

func TestInvalidConfigCallbackNamesField(t *testing.T) {
	for _, tc := range []struct {
		field  string
		change func(*auditlog.Config)
	}{
		{"ChunkSize", func(cfg *auditlog.Config) { cfg.ChunkSize = 0 }},
		{"RetentionDays", func(cfg *auditlog.Config) { cfg.RetentionDays = new(-1) }},
	} {
		t.Run(tc.field, func(t *testing.T) {
			assertStartupError(t, config.NewEnv(nil), auditlog.New(tc.change), tc.field)
		})
	}
}

func assertStartupError(t *testing.T, env *config.Env, pkg *auditlog.Package, want string) {
	t.Helper()
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Env:      env,
		Packages: []laravel.Package{pkg},
	})
	if app != nil {
		t.Cleanup(func() {
			if err := app.Close(); err != nil {
				t.Error(err)
			}
		})
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("startup error = %v, want %s", err, want)
	}
}
