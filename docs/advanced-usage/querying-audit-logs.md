---
description: "Look up an event by ID or filter a tenant feed using the audit log model."
title: "Querying Audit Logs"
weight: 1
---

Use the Laravel Go model functions with `auditlog.Log`:

```go
log, err := model.Find[auditlog.Log](ctx, id)
```

`log.Actor` is an `auditlog.Identity`, `log.Targets.V` is a slice of identities, and `log.Metadata` is a map. JSON numbers in metadata decode as `float64`. Optional values such as the actor name use pointers.

When the event has [recorded changes](../basic-usage/recording-audit-logs#recording-attribute-changes), `log.AttributeChanges.V.Before` and `log.AttributeChanges.V.After` contain the changed attributes as maps. JSON numbers in these maps decode as `float64`. Check `log.AttributeChanges != nil` before accessing them.

Filter by tenant and bucket to build a feed. Arrow notation selects fields inside a JSON column:

```go
logs, err := model.Query[auditlog.Log]().
	WhereEq("tenant_id", "org_12").
	WhereEq("bucket", "workspace").
	WhereEq("metadata->visibility", "private").
	OrderByDesc("occurred_at").
	OrderByDesc("id").
	Limit(20).
	Get(ctx)
```

Use `OccurredAt` for the time of the action and `InsertedAt` for the time it reached the database. Both use the connection's timestamp precision, which defaults to microseconds.

The targets column is a JSON array. Laravel Go's arrow notation requires an object key before an array index. To match the first target by ID, pass a database expression with a bound value:

```go
targetID := "json_extract(targets, '$[0].id') = ?"
if db.From(ctx).Dialect() == db.Postgres {
	targetID = "targets->0->>'id' = ?"
}
logs, err := model.Query[auditlog.Log]().WhereRaw(targetID, "doc_5").Get(ctx)
```

## Custom storage

The package model always reads `audit_logs`. If only the connection changes, pass its context to the same model:

```go
archive := db.Connection(ctx, "archive")
log, err := model.Find[auditlog.Log](archive, id)
```

For a renamed table, use the query builder directly:

```go
count, err := db.Table("event_history").WhereEq("event", "document.published").Count(archive)
```

An application model can also declare the columns it needs, define scopes, and load relationships. This example loads the team identified by `tenant_id` when the teams and audit events share a database:

```go
type EventHistory struct {
	ID       string
	Event    string
	Team     *Team `model:"belongs_to,foreign_key=tenant_id"`
	TenantID string
}

func (EventHistory) TableName() string { return "event_history" }

func Published(q *model.Builder[EventHistory]) *model.Builder[EventHistory] {
	return q.WhereEq("event", "document.published")
}
```

```go
logs, err := model.Query[EventHistory]().Scope(Published).With("team").Get(archive)
```
