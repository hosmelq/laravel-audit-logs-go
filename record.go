package auditlog

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// LogData holds the attributes of a prepared or hand-built audit event.
type LogData struct {
	Actor                  Identity
	AttributeChanges       *AttributeChanges
	Bucket                 string
	CorrelationID          *string
	Description            string
	Event                  string
	ID                     string
	Metadata               Metadata
	OccurredAt             time.Time
	RemoteIP               *string
	Source                 string
	Targets                []Identity
	TenantID               string
	UserAgent              *string
	WithoutRequestMetadata bool
}

func (log LogData) validateIdentities() error {
	if err := log.Actor.validate(); err != nil {
		return err
	}
	for _, target := range log.Targets {
		if err := target.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (log LogData) withDefaults(ctx context.Context, cfg Config) LogData {
	if log.CorrelationID != nil && strings.TrimSpace(*log.CorrelationID) == "" {
		log.CorrelationID = nil
	}
	if log.ID == "" {
		log.ID = cfg.NewLogID()
	}
	if log.OccurredAt.IsZero() {
		log.OccurredAt = date.Now(ctx)
	}
	if changes := log.AttributeChanges; changes != nil && len(changes.After)+len(changes.Before) == 0 {
		log.AttributeChanges = nil
	}
	request := log.requestMetadata(ctx)
	log.RemoteIP, log.UserAgent = request.remoteIP, request.userAgent
	return log
}

// Record writes prepared or hand-built events in one transaction.
func (s *Service) Record(ctx context.Context, logs ...LogData) error {
	if len(logs) == 0 {
		return nil
	}
	correlationID, _ := ctx.Value(correlationKey{}).(*string)
	prepared := make([]LogData, 0, len(logs))
	for _, log := range logs {
		if err := log.Metadata.validate(); err != nil {
			return err
		}
		if err := log.validateIdentities(); err != nil {
			return err
		}
		log = log.redacted(s.config).withDefaults(ctx, s.config)
		if log.CorrelationID == nil {
			if correlationID == nil && len(logs) >= 2 {
				correlationID = new(s.config.NewCorrelationID())
			}
			log.CorrelationID = correlationID
		}
		prepared = append(prepared, log)
	}

	if record := s.fake.Recorder(); record != nil {
		record(prepared)
		return nil
	}

	return db.Transaction(s.storage(ctx), func(ctx context.Context) error {
		table := db.Table(s.config.Table)
		for chunk := range slices.Chunk(prepared, s.config.ChunkSize) {
			rows := make([]db.Values, 0, len(chunk))
			insertedAt := date.Now(ctx)
			for _, log := range chunk {
				rows = append(rows, log.row(insertedAt, s.config.RetentionDays))
			}
			if err := table.Insert(ctx, rows...); err != nil {
				return err
			}
		}
		return nil
	})
}

func (log LogData) row(insertedAt time.Time, retentionDays *int) db.Values {
	var expiresAt *time.Time
	if retentionDays != nil {
		expiresAt = new(log.OccurredAt.AddDate(0, 0, *retentionDays))
	}
	return db.Values{
		"actor_id":          log.Actor.ID,
		"actor_metadata":    log.Actor.Metadata,
		"actor_name":        log.Actor.Name,
		"actor_type":        log.Actor.Type,
		"attribute_changes": log.AttributeChanges,
		"bucket":            log.Bucket,
		"correlation_id":    log.CorrelationID,
		"description":       log.Description,
		"event":             log.Event,
		"expires_at":        expiresAt,
		"id":                log.ID,
		"inserted_at":       insertedAt,
		"metadata":          log.Metadata,
		"occurred_at":       log.OccurredAt,
		"remote_ip":         log.RemoteIP,
		"source":            log.Source,
		"targets":           db.NewJSON(log.Targets),
		"tenant_id":         log.TenantID,
		"user_agent":        log.UserAgent,
	}
}
