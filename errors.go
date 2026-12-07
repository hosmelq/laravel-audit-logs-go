package auditlog

import "fmt"

// InvalidIdentityError reports an actor or target missing a type or ID.
type InvalidIdentityError struct {
	Field string
}

func (e *InvalidIdentityError) Error() string {
	return "auditlog: an identity requires a non-empty " + e.Field
}

// InvalidMetadataError identifies a key whose value is not a scalar or nil.
type InvalidMetadataError struct {
	Key string
}

func (e *InvalidMetadataError) Error() string {
	return fmt.Sprintf("auditlog: metadata key %q requires a string, integer, float, boolean, or nil", e.Key)
}
