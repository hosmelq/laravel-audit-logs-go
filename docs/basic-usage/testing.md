---
description: "Keep audit logs in memory and assert which events your application recorded."
title: "Testing Audit Logs"
weight: 3
---

Import `github.com/hosmelq/laravel-audit-logs-go/auditlogtest` in your application test. Install the fake with `auditlogtest.New(t, client)` before making the request:

```go
func TestPublishingADocument(t *testing.T) {
	client := tests.New(t)
	logs := auditlogtest.New(t, client)

	logs.AssertNothingRecorded()
	client.Post("/documents/42/publish", nil).AssertRedirect("/documents/42")
	logs.AssertRecorded("document.published")
	logs.AssertRecordedTimes("document.published", 1)
	logs.AssertNotRecorded("document.archived")
}
```

The fake belongs to the client's application. Keep the fake returned by the first call. A second call for the same application fails the test.

Both the event builder and `Service.Record` record in memory. They apply the usual defaults, generated IDs, [context resolvers](../configuration#resolve-the-actor-and-tenant), request metadata, [correlation](../advanced-usage/correlating-logs), and [redaction rules](../advanced-usage/redacting-sensitive-data). The fake ignores retention, table, connection, and insert chunk settings.

## Match recorded logs

Each event assertion takes an event name. `AssertRecorded` and `AssertNotRecorded` accept optional predicates. A log matches when its event name matches and it satisfies every predicate:

```go
logs.AssertRecorded("document.published", func(log auditlog.LogData) bool {
	return log.Actor.ID == "member_42" && log.TenantID == "org_12"
})
```

`AssertRecordedTimes(event, count)` counts every log for that event. Use `logs.Recorded()` to inspect every `auditlog.LogData` in recording order, including repeated events.

## Assert correlations

Use `AssertRecordedInCorrelation` to check that at least one [correlation ID](../advanced-usage/correlating-logs) contains every named event. The assertion ignores logs without a correlation ID.

```go
logs.AssertRecordedInCorrelation("document.published", "notification.sent")
```
