---
description: "Record events in one transaction or link separate writes with a shared correlation ID."
title: "Batching and Correlating Logs"
weight: 3
---

## Record a batch

Pass [prepared or hand-built logs](../basic-usage/recording-audit-logs#record-data-objects) to the service in one call:

```go
return auditlog.From(ctx).Record(ctx, logs...)
```

The service writes every log in one transaction. Each insert contains up to `AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE` rows (500 by default). If an insert fails, all earlier chunks roll back. An empty batch writes nothing.

In a batch of two or more logs, every log missing a correlation ID receives the same generated ID. An individual log outside a scope receives no automatic correlation ID. To supply your own, call `CorrelationID(id)` on the builder or set `LogData.CorrelationID`. An empty or whitespace-only ID counts as missing.

## Correlate separate calls

Use `Correlate` to give separate writes a generated ID. Pass the callback context to each write:

```go
service := auditlog.From(ctx)
return service.Correlate(ctx, func(ctx context.Context) error {
	if err := service.Event("document.published").Record(ctx); err != nil {
		return err
	}
	return service.Event("notification.sent").Record(ctx)
})
```

Use `CorrelateWith` to link a log to an existing operation, such as the request ID in an HTTP handler:

```go
return service.CorrelateWith(r.Context(), r.Header.Get("X-Request-Id"), func(ctx context.Context) error {
	return service.Event("document.published").Record(ctx)
})
```

Inside a scope, both single writes and batches use the scope's ID unless a log has its own. The innermost scope takes precedence. After its callback finishes, the outer context still carries its original ID. A blank ID runs the callback in the current scope. Both methods return the callback's error. For writes that must roll back together, pass the logs to a single `Record` call.

A synchronously dispatched job inherits the caller's context and correlation ID. Jobs processed by a queue worker start with their own context.
