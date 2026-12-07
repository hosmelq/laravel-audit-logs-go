package auditlog

import (
	"context"
	"errors"
	"strconv"

	"go.laravel.com/config"
)

// Config holds the audit log settings for one application.
type Config struct {
	Actor                func(context.Context) (*Identity, error)
	Bucket               string
	CaptureRemoteIP      bool
	CaptureUserAgent     bool
	ChunkSize            int
	Connection           string
	NewCorrelationID     func() string
	NewLogID             func() string
	RedactionExclude     []string
	RedactionMask        []string
	RedactionReplacement string
	RetentionDays        *int
	Source               string
	Table                string
	Tenant               func(context.Context) (string, error)
}

func readConfig(env *config.Env) Config {
	return Config{
		Bucket:               env.String("AUDIT_LOG_DEFAULTS_BUCKET", "application"),
		CaptureRemoteIP:      env.Bool("AUDIT_LOG_REQUEST_CAPTURE_REMOTE_IP", true),
		CaptureUserAgent:     env.Bool("AUDIT_LOG_REQUEST_CAPTURE_USER_AGENT", true),
		ChunkSize:            env.Value("AUDIT_LOG_STORAGE_INSERT_CHUNK_SIZE", 500, wholeNumberFrom(1)),
		Connection:           env.String("AUDIT_LOG_STORAGE_CONNECTION", ""),
		RedactionExclude:     env.List("AUDIT_LOG_REDACTION_EXCLUDE"),
		RedactionMask:        env.List("AUDIT_LOG_REDACTION_MASK"),
		RedactionReplacement: env.String("AUDIT_LOG_REDACTION_REPLACEMENT", "[REDACTED]"),
		RetentionDays:        env.Value("AUDIT_LOG_RETENTION_DAYS", (*int)(nil), parseRetentionDays),
		Source:               env.String("AUDIT_LOG_DEFAULTS_SOURCE", "platform"),
		Table:                env.String("AUDIT_LOG_STORAGE_TABLE", "audit_logs"),
	}
}

func parseRetentionDays(value string) (*int, error) {
	days, err := wholeNumberFrom(0)(value)
	if err != nil {
		return nil, err
	}
	return &days, nil
}

// wholeNumberFrom parses a base-10 integer of at least minimum, with an error
// that completes the framework's `NAME is set to "value", which ...` phrase.
func wholeNumberFrom(minimum int) func(string) (int, error) {
	return func(value string) (int, error) {
		n, err := strconv.Atoi(value)
		if err != nil || n < minimum {
			return 0, errors.New("isn't a whole number of at least " + strconv.Itoa(minimum))
		}
		return n, nil
	}
}

func (c Config) validate() error {
	if c.ChunkSize < 1 {
		return errors.New("ChunkSize must be at least 1")
	}
	if c.RetentionDays != nil && *c.RetentionDays < 0 {
		return errors.New("RetentionDays must be non-negative")
	}
	return nil
}
