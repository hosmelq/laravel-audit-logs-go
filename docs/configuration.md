---
description: "Choose event defaults and configure audit log settings in the application environment."
title: "Configuration"
weight: 3
---

The package reads its settings from the Laravel application environment at startup. Bucket and source provide defaults for events created with the builder. The storage table and connection apply to migrations, writes, and pruning. Set either request capture flag to `false` to disable automatic capture of that field. Explicit values still apply. [Redaction rules](advanced-usage/redacting-sensitive-data) apply when an event is recorded. The insert chunk size controls how many events [a batch](advanced-usage/correlating-logs) writes per statement. The retention setting sets each new log's expiry, as described below.

| Variable | Field | Type | Default |
| --- | --- | --- | --- |
| `AUDIT_LOG_DEFAULTS_BUCKET` | `Bucket` | String | `application` |
| `AUDIT_LOG_DEFAULTS_SOURCE` | `Source` | String | `platform` |
| `AUDIT_LOG_REDACTION_EXCLUDE` | `RedactionExclude` | Comma-separated keys | Empty |
| `AUDIT_LOG_REDACTION_MASK` | `RedactionMask` | Comma-separated keys | Empty |
| `AUDIT_LOG_REDACTION_REPLACEMENT` | `RedactionReplacement` | String | `[REDACTED]` |
| `AUDIT_LOG_REQUEST_CAPTURE_REMOTE_IP` | `CaptureRemoteIP` | Boolean | `true` |
| `AUDIT_LOG_REQUEST_CAPTURE_USER_AGENT` | `CaptureUserAgent` | Boolean | `true` |
| `AUDIT_LOG_RETENTION_DAYS` | `RetentionDays` | Non-negative integer | Unset |
| `AUDIT_LOG_STORAGE_CONNECTION` | `Connection` | String | Empty (default connection) |
| `AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE` | `ChunkSize` | Positive integer | `500` |
| `AUDIT_LOG_STORAGE_TABLE` | `Table` | String | `audit_logs` |

Invalid booleans, non-integer or negative retention periods, and chunk sizes below one or outside the integer format stop application startup.

Pass callbacks to `auditlog.New` to override settings in code. They run in the order supplied, after the package reads the environment:

```go
auditlog.New(func(cfg *auditlog.Config) {
	cfg.Bucket = "security"
	cfg.Source = "backoffice"
})
```

## Customize generated IDs

The default log and correlation IDs consist of `log_` and `cor_`, respectively, followed by a ULID. To choose a different format for this application, set either generator in the package configuration. Explicit IDs take precedence.

```go
auditlog.New(func(cfg *auditlog.Config) {
	cfg.NewCorrelationID = func() string { return "operation_" + str.ULID() }
	cfg.NewLogID = func() string { return "event_" + str.ULID() }
})
```

This example uses `str` from `go.laravel.com/str`.

## Resolve the actor and tenant

Set `Actor` and `Tenant` on the package configuration to resolve values for this application. This example uses `auth.ID` from `go.laravel.com/auth`. It returns an empty string for guests and for contexts without an authentication guard, including background jobs.

```go
type tenantKey struct{}

auditlog.New(func(cfg *auditlog.Config) {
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
})
```

In this example the application sets the tenant with `context.WithValue(ctx, tenantKey{}, id)`. Each call to the builder's `Prepare(ctx)` or `Record(ctx)` resolves missing values from the supplied context. An explicit actor or tenant skips its resolver, including an explicit `Tenant("")`. A resolver that returns a nil actor or an empty tenant leaves the system actor or empty tenant in place. A resolver error returns from either method and prevents recording.

## Retention

Set `AUDIT_LOG_RETENTION_DAYS` to the number of days to keep new logs. Each log expires that many calendar days after its occurrence time. A value of `0` makes a log eligible for pruning as soon as it occurs. Leaving the setting unset stores a null `expires_at` and keeps the log indefinitely. Changing the setting affects future writes only.

Run `laravel audit-log:prune` to delete expired logs in batches and print the number deleted. It removes rows whose expiry is at or before the start of the command. Rows with a future or null expiry are kept.

The application owns the schedule. To prune daily, add the command to the schedule in `commands/schedule.go`:

```go
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("audit-log:prune").Daily()
}
```

## Storage

Set the table name and a connection from your application's `Database.Connections` before running the first migration:

```dotenv
AUDIT_LOG_STORAGE_CONNECTION=archive
AUDIT_LOG_STORAGE_TABLE=event_history
```

With these settings, `migrate` creates `event_history` on `archive` outside the automatic transaction, then records the migration on the connection being migrated. Leave the storage connection empty to use the automatic transaction on the connection selected by `migrate`. For example, `laravel migrate --database archive` then creates the table on `archive`. Setting a new name after installation requires an application migration to rename the existing table or move its data.

Leave `AUDIT_LOG_STORAGE_CONNECTION` empty in tests using `laraveltest.RefreshDatabase`. Its migration context cannot select another connection. To exercise a configured connection, run `client.Command("migrate").AssertSuccessful()` in a test application without `RefreshDatabase`.

For reads, see [Querying Audit Logs](advanced-usage/querying-audit-logs#custom-storage).
