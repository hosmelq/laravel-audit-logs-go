package auditlog

import (
	"database/sql/driver"
	"reflect"
	"time"

	"go.laravel.com/db"
)

// Metadata holds the flat attributes of an event or identity.
type Metadata map[string]any

// Value encodes the metadata as a JSON object.
func (m Metadata) Value() (driver.Value, error) { return db.NewJSON(m).Value() }

// Scan reads a JSON object from the database.
func (m *Metadata) Scan(src any) error {
	var column db.JSON[Metadata]
	if err := column.Scan(src); err != nil {
		return err
	}
	*m = column.V
	return nil
}

// Identity describes an actor or target.
type Identity struct {
	ID       string   `json:"id"`
	Metadata Metadata `json:"metadata"`
	Name     *string  `json:"name"`
	Type     string   `json:"type"`
}

// AttributeChanges holds the previous and new values of changed attributes.
type AttributeChanges struct {
	After  map[string]any `json:"after"`
	Before map[string]any `json:"before"`
}

// Value encodes the attribute changes as a JSON object.
func (c AttributeChanges) Value() (driver.Value, error) { return db.NewJSON(c).Value() }

// Log is a recorded event. Query it with Laravel's model functions.
type Log struct {
	ID               string                     `json:"id"`
	Actor            Identity                   `db:",embed" json:"actor"`
	AttributeChanges *db.JSON[AttributeChanges] `json:"attribute_changes"`
	Bucket           string                     `json:"bucket"`
	CorrelationID    *string                    `json:"correlation_id"`
	Description      string                     `json:"description"`
	Event            string                     `json:"event"`
	ExpiresAt        *time.Time                 `json:"expires_at"`
	InsertedAt       time.Time                  `json:"inserted_at"`
	Metadata         Metadata                   `json:"metadata"`
	OccurredAt       time.Time                  `json:"occurred_at"`
	RemoteIP         *string                    `json:"remote_ip"`
	Source           string                     `json:"source"`
	Targets          db.JSON[[]Identity]        `json:"targets"`
	TenantID         string                     `json:"tenant_id"`
	UserAgent        *string                    `json:"user_agent"`
}

// TableName returns the audit log model's table.
func (Log) TableName() string { return "audit_logs" }

// Identifier is implemented by application types that describe their audit identity.
type Identifier interface {
	AuditLogIdentity() Identity
}

// AuditLogIdentity allows an explicit identity to serve as an actor or target.
func (i Identity) AuditLogIdentity() Identity { return i }

func (i Identity) validate() error {
	if i.Type == "" {
		return &InvalidIdentityError{Field: "type"}
	}
	if i.ID == "" {
		return &InvalidIdentityError{Field: "ID"}
	}
	return i.Metadata.validate()
}

func (m Metadata) validate() error {
	for key, value := range m {
		switch reflect.ValueOf(value).Kind() {
		case reflect.Invalid, reflect.Bool, reflect.String,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
			reflect.Float32, reflect.Float64:
		default:
			return &InvalidMetadataError{Key: key}
		}
	}
	return nil
}
