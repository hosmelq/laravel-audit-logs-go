---
description: "Store a domain action with explicit attributes or application defaults."
title: "Recording Audit Logs"
weight: 1
---

Start an event from the application context and call `Record` to write it:

```go
return auditlog.From(ctx).Event("document.shared").
	Tenant("org_12").
	Actor(member).
	Target(auditlog.Identity{ID: "doc_5", Type: "document"}).
	Metadata(auditlog.Metadata{"recipient_count": 2, "visibility": "private"}).
	Description("Shared the meeting minutes").
	Bucket("workspace").
	Source("backoffice").
	Record(ctx)
```

`Actor` replaces the previous actor. Call `Target` for each affected resource. Both accept application types that [describe an audit identity](audit-log-identities).

Event and identity metadata use string keys with string, integer, float, boolean, or nil values. Other values, such as maps, slices, or structs, cause `Prepare` and `Record` to return `*auditlog.InvalidMetadataError`. Each call to `Metadata` replaces the event metadata.

When you omit the actor or tenant, the application can [resolve it from the context](../configuration#resolve-the-actor-and-tenant). The fallback actor has type and ID `system` and name `System`. The fallback tenant and the default description are empty strings. Metadata and targets start empty. The [configuration](../configuration) supplies the default bucket and source.

The service generates an ID consisting of `log_` and a ULID. To import a historical event, pass `ID("import_42")` and `OccurredAt(when)` before recording. The occurrence time defaults to the application clock when the log is prepared. The insertion time always reflects the write.

## Record data objects

Call `Prepare(ctx)` to capture the event ID, occurrence time, resolved actor and tenant, and request metadata. The returned `LogData` can be recorded later. For example, record a prepared event alongside an imported event:

```go
service := auditlog.From(ctx)
published, err := service.Event("document.published").Tenant("org_12").Prepare(ctx)
if err != nil {
	return err
}
return service.Record(ctx, published, auditlog.LogData{
	Actor:    auditlog.Identity{ID: "member_42", Type: "user"},
	Bucket:   "delivery",
	Event:    "notification.sent",
	Source:   "import",
	TenantID: "org_12",
})
```

A hand-built log uses the actor, bucket, event, source, and tenant you supply. Empty strings for bucket, event, and source are stored as supplied. The actor and each target need a type and an ID. Recording generates a missing ID and occurrence time, fills missing request metadata from the recording context, and stores empty attribute changes as null. Set `WithoutRequestMetadata: true` to omit both request fields, including explicit values.

See [Batching and Correlating Logs](../advanced-usage/correlating-logs) for transaction boundaries and shared correlation IDs.

## Recording attribute changes

Pass the before and after snapshots to `Changes`:

```go
return auditlog.From(ctx).Event("document.updated").
	Changes(
		map[string]any{"title": "Draft", "visibility": "private"},
		map[string]any{"published": true, "title": "Release notes", "visibility": "private"},
	).
	Record(ctx)
```

The log stores both titles, includes `published` only in `after`, and omits the unchanged `visibility`. A removed attribute appears only in `before`. A missing key differs from a key set to `nil`.

Comparison is strict: `1`, `"1"`, and `1.0` are distinct, as are `0` and `false`, or `""` and `nil`. Integers of any size compare by value, so an `int64` read from the database equals the same `int` in code, and slices and maps compare by their contents. When a nested map or slice differs, the log stores the whole value. Identical snapshots leave `attribute_changes` null.

[Redaction rules](../advanced-usage/redacting-sensitive-data) apply to changed attribute names after the snapshots are compared.

## Request metadata

When you prepare or record a log during an HTTP request, the package captures the client IP and the `User-Agent` header when present. The IP comes from Laravel Go and honors the trusted proxies configured by the application. To disable automatic capture of either field, use its [configuration flag](../configuration). To remove the middleware in the application's middleware callback, call `m.Remove(auditlog.CaptureRequestMetadata{})`.

Commands and jobs processed by a queue worker have no request metadata by default. Jobs dispatched through the `sync` connection or with `queue.DispatchSync` run inline and see the calling request's values.

Use `RemoteIP(ip)` or `UserAgent(agent)` to supply an explicit value, for example when importing an event. Each replaces only its own field. Call `WithoutRequestMetadata()` to store neither field, even when the event has explicit values.
