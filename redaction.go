package auditlog

import (
	"maps"
	"slices"
)

func (log LogData) redacted(cfg Config) LogData {
	if len(cfg.RedactionExclude)+len(cfg.RedactionMask) == 0 {
		return log
	}

	log.Metadata = cfg.redactKeys(log.Metadata)
	log.Actor.Metadata = cfg.redactKeys(log.Actor.Metadata)
	log.Targets = slices.Clone(log.Targets)
	for i := range log.Targets {
		log.Targets[i].Metadata = cfg.redactKeys(log.Targets[i].Metadata)
	}
	if log.AttributeChanges != nil {
		changes := *log.AttributeChanges
		changes.After = cfg.redactKeys(changes.After)
		changes.Before = cfg.redactKeys(changes.Before)
		log.AttributeChanges = &changes
	}
	return log
}

func (c Config) redactKeys(values map[string]any) map[string]any {
	result := maps.Clone(values)
	for _, key := range c.RedactionExclude {
		delete(result, key)
	}
	for _, key := range c.RedactionMask {
		if _, exists := result[key]; exists {
			result[key] = c.RedactionReplacement
		}
	}
	return result
}
