// Package fake connects the audit log service to its application test fake.
package fake

import "sync/atomic"

// Slot holds an optional in-memory recorder for one application.
type Slot[T any] struct {
	record atomic.Pointer[func([]T)]
}

// Install sets the recorder if the application does not already have one.
func (s *Slot[T]) Install(record func([]T)) bool {
	return s.record.CompareAndSwap(nil, &record)
}

// Recorder returns the installed recorder, or nil for database storage.
func (s *Slot[T]) Recorder() func([]T) {
	if record := s.record.Load(); record != nil {
		return *record
	}
	return nil
}
