package auditlog

import (
	"context"
	"math"
	"reflect"
	"time"
)

// PendingLog collects the attributes of one event.
type PendingLog struct {
	actor                  *Identity
	attributeChanges       *AttributeChanges
	bucket                 string
	correlationID          *string
	description            string
	event                  string
	id                     string
	metadata               Metadata
	occurredAt             time.Time
	remoteIP               *string
	service                *Service
	source                 string
	targets                []Identity
	tenantID               *string
	userAgent              *string
	withoutRequestMetadata bool
}

// Event starts a log for the named event.
func (s *Service) Event(name string) *PendingLog {
	return &PendingLog{
		bucket:  s.config.Bucket,
		event:   name,
		service: s,
		source:  s.config.Source,
	}
}

// Actor replaces the actor responsible for the event.
func (p *PendingLog) Actor(actor Identifier) *PendingLog {
	p.actor = new(actor.AuditLogIdentity())
	return p
}

// Bucket sets the bucket the event belongs to.
func (p *PendingLog) Bucket(bucket string) *PendingLog {
	p.bucket = bucket
	return p
}

// Changes records the attributes that differ between two snapshots.
func (p *PendingLog) Changes(before, after map[string]any) *PendingLog {
	changes := AttributeChanges{After: map[string]any{}, Before: map[string]any{}}
	for key, previous := range before {
		current, exists := after[key]
		if exists && reflect.DeepEqual(normalized(previous), normalized(current)) {
			continue
		}
		changes.Before[key] = previous
		if exists {
			changes.After[key] = current
		}
	}
	for key, current := range after {
		if _, exists := before[key]; !exists {
			changes.After[key] = current
		}
	}
	p.attributeChanges = &changes
	return p
}

// CorrelationID links the event to other logs from the same operation.
func (p *PendingLog) CorrelationID(id string) *PendingLog {
	p.correlationID = &id
	return p
}

// Description sets a human-readable description.
func (p *PendingLog) Description(description string) *PendingLog {
	p.description = description
	return p
}

// ID sets the event's identifier.
func (p *PendingLog) ID(id string) *PendingLog {
	p.id = id
	return p
}

// Metadata replaces the event's metadata.
func (p *PendingLog) Metadata(metadata Metadata) *PendingLog {
	p.metadata = metadata
	return p
}

// OccurredAt sets when the event happened.
func (p *PendingLog) OccurredAt(occurredAt time.Time) *PendingLog {
	p.occurredAt = occurredAt
	return p
}

// RemoteIP sets the client address explicitly.
func (p *PendingLog) RemoteIP(ip string) *PendingLog {
	p.remoteIP = &ip
	return p
}

// Source sets where the event originated.
func (p *PendingLog) Source(source string) *PendingLog {
	p.source = source
	return p
}

// Target appends an identity affected by the event.
func (p *PendingLog) Target(target Identifier) *PendingLog {
	p.targets = append(p.targets, target.AuditLogIdentity())
	return p
}

// Tenant sets the tenant the event belongs to.
func (p *PendingLog) Tenant(id string) *PendingLog {
	p.tenantID = &id
	return p
}

// UserAgent sets the user agent explicitly.
func (p *PendingLog) UserAgent(agent string) *PendingLog {
	p.userAgent = &agent
	return p
}

// WithoutRequestMetadata omits both captured and explicit request values.
func (p *PendingLog) WithoutRequestMetadata() *PendingLog {
	p.withoutRequestMetadata = true
	return p
}

// Prepare resolves the event attributes from ctx without writing the log.
func (p *PendingLog) Prepare(ctx context.Context) (LogData, error) {
	log, err := p.data(ctx)
	if err != nil {
		return LogData{}, err
	}
	if err := log.Metadata.validate(); err != nil {
		return LogData{}, err
	}
	if err := log.validateIdentities(); err != nil {
		return LogData{}, err
	}
	return log.withDefaults(ctx, p.service.config), nil
}

func (p *PendingLog) data(ctx context.Context) (LogData, error) {
	actor := p.actor
	if actor == nil && p.service.config.Actor != nil {
		resolved, err := p.service.config.Actor(ctx)
		if err != nil {
			return LogData{}, err
		}
		actor = resolved
	}
	if actor == nil {
		actor = &Identity{ID: "system", Name: new("System"), Type: "system"}
	}
	log := LogData{
		Actor:                  *actor,
		AttributeChanges:       p.attributeChanges,
		Bucket:                 p.bucket,
		CorrelationID:          p.correlationID,
		Description:            p.description,
		Event:                  p.event,
		ID:                     p.id,
		Metadata:               p.metadata,
		OccurredAt:             p.occurredAt,
		RemoteIP:               p.remoteIP,
		Source:                 p.source,
		Targets:                p.targets,
		UserAgent:              p.userAgent,
		WithoutRequestMetadata: p.withoutRequestMetadata,
	}
	if p.tenantID != nil {
		log.TenantID = *p.tenantID
	} else if p.service.config.Tenant != nil {
		resolved, err := p.service.config.Tenant(ctx)
		if err != nil {
			return LogData{}, err
		}
		log.TenantID = resolved
	}
	return log, nil
}

// Record writes the event to the database.
func (p *PendingLog) Record(ctx context.Context) error {
	log, err := p.data(ctx)
	if err != nil {
		return err
	}
	return p.service.Record(ctx, log)
}

// normalized widens integers to int64 and floats to float64, and rebuilds
// slices and string-keyed maps as []any and map[string]any, so a value read
// from the database as int64 equals the same int written in code, while an
// integer still differs from a float or a string.
func normalized(value any) any {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if n := v.Uint(); n <= math.MaxInt64 {
			return int64(n)
		}
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Array, reflect.Slice:
		items := make([]any, v.Len())
		for i := range items {
			items[i] = normalized(v.Index(i).Interface())
		}
		return items
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return value
		}
		entries := make(map[string]any, v.Len())
		for iter := v.MapRange(); iter.Next(); {
			entries[iter.Key().String()] = normalized(iter.Value().Interface())
		}
		return entries
	default:
		return value
	}
}
