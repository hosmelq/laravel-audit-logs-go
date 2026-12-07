// Package auditlogtest records audit logs in memory for application tests.
package auditlogtest

import (
	"context"
	"slices"
	"sync"
	"testing"

	auditlog "github.com/hosmelq/laravel-audit-logs-go"
	"github.com/hosmelq/laravel-audit-logs-go/internal/fake"
	laravel "go.laravel.com"
)

// Fake holds the audit logs recorded by one test application.
type Fake struct {
	t testing.TB

	mu   sync.Mutex
	logs []auditlog.LogData
}

// New installs a fake for the client's application. A second call fails the test.
func New(t testing.TB, client interface{ Context() context.Context }) *Fake {
	t.Helper()
	f := &Fake{t: t}
	slot := laravel.ServicesOf[*fake.Slot[auditlog.LogData]](client.Context())
	if !slot.Install(f.record) {
		t.Fatalf("auditlogtest.New: the application under test has this kind of fake already, from an earlier call: keep the fake that call returned, and assert on it")
	}
	return f
}

func (f *Fake) record(logs []auditlog.LogData) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.logs = append(f.logs, logs...)
}

// Recorded returns all logs in the order they were recorded.
func (f *Fake) Recorded() []auditlog.LogData {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.logs)
}

// AssertNothingRecorded fails the test if any audit log was recorded.
func (f *Fake) AssertNothingRecorded() {
	f.t.Helper()
	if logs := f.Recorded(); len(logs) > 0 {
		f.t.Errorf("auditlogtest: expected no audit logs, but recorded %d, starting with %q", len(logs), logs[0].Event)
	}
}

// AssertNotRecorded fails the test if a log for event satisfies every predicate.
func (f *Fake) AssertNotRecorded(event string, match ...func(auditlog.LogData) bool) {
	f.t.Helper()
	if f.count(event, match) > 0 {
		f.t.Errorf("auditlogtest: unexpectedly recorded a matching %q log", event)
	}
}

// AssertRecorded fails the test unless a log for event satisfies every predicate.
func (f *Fake) AssertRecorded(event string, match ...func(auditlog.LogData) bool) {
	f.t.Helper()
	if f.count(event, match) == 0 {
		f.t.Errorf("auditlogtest: expected a matching %q log to be recorded. Recorded: %v", event, f.events())
	}
}

// events returns the event names recorded so far, in order.
func (f *Fake) events() []string {
	logs := f.Recorded()
	names := make([]string, len(logs))
	for i, log := range logs {
		names[i] = log.Event
	}
	return names
}

// AssertRecordedInCorrelation fails the test unless one correlation ID contains all events.
func (f *Fake) AssertRecordedInCorrelation(events ...string) {
	f.t.Helper()
	if len(events) == 0 {
		f.t.Errorf("auditlogtest: expected at least one event for the correlation assertion")
		return
	}
	groups := make(map[string]map[string]bool)
	for _, log := range f.Recorded() {
		if log.CorrelationID == nil {
			continue
		}
		id := *log.CorrelationID
		if groups[id] == nil {
			groups[id] = make(map[string]bool)
		}
		groups[id][log.Event] = true
	}
	for _, group := range groups {
		if !slices.ContainsFunc(events, func(event string) bool { return !group[event] }) {
			return
		}
	}
	f.t.Errorf("auditlogtest: expected events %q to share a correlation ID", events)
}

// AssertRecordedTimes fails the test unless event was recorded exactly count times.
func (f *Fake) AssertRecordedTimes(event string, count int) {
	f.t.Helper()
	if got := f.count(event, nil); got != count {
		f.t.Errorf("auditlogtest: expected %q to be recorded %d times, got %d", event, count, got)
	}
}

func (f *Fake) count(event string, match []func(auditlog.LogData) bool) int {
	count := 0
	for _, log := range f.Recorded() {
		if log.Event != event {
			continue
		}
		if !slices.ContainsFunc(match, func(predicate func(auditlog.LogData) bool) bool {
			return !predicate(log)
		}) {
			count++
		}
	}
	return count
}
