package auditlog

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type pruneCommand struct {
	service *Service
}

func (pruneCommand) Name() string        { return "audit-log:prune" }
func (pruneCommand) Description() string { return "Delete expired audit logs" }

func (p pruneCommand) Run(ctx context.Context, c *console.Console) error {
	const batchSize = 100
	ctx = p.service.storage(ctx)
	expired := db.Table(p.service.config.Table).WhereLe("expires_at", date.Now(ctx))
	var total int64
	for {
		ids, err := expired.Limit(batchSize).Pluck[string](ctx, "id")
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			break
		}
		deleted, err := expired.WhereIn("id", ids).Delete(ctx)
		if err != nil {
			return err
		}
		total += deleted
	}
	c.Linef("Deleted %d audit logs.", total)
	return nil
}
