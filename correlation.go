package auditlog

import (
	"context"
	"strings"
)

type correlationKey struct{}

// Correlate runs fn with a generated correlation ID.
func (s *Service) Correlate(ctx context.Context, fn func(context.Context) error) error {
	return s.CorrelateWith(ctx, s.config.NewCorrelationID(), fn)
}

// CorrelateWith runs fn with the chosen correlation ID. A blank ID keeps the current scope.
func (s *Service) CorrelateWith(ctx context.Context, id string, fn func(context.Context) error) error {
	if strings.TrimSpace(id) != "" {
		ctx = context.WithValue(ctx, correlationKey{}, &id)
	}
	return fn(ctx)
}
