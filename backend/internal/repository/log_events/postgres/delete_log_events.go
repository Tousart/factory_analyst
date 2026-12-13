package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// DeleteLogEvents удаляет события журнала по фильтру; без фильтров - все события.
// DELETE, а не TRUNCATE: TRUNCATE берёт эксклюзивную блокировку таблицы и ждёт параллельные записи событий.
func (r *Repository) DeleteLogEvents(ctx context.Context, filter models.LogEventDeleteFilter) error {
	var (
		conds []string
		args  []any
	)

	if len(filter.Levels) > 0 {
		levels := make([]string, 0, len(filter.Levels))
		for _, l := range filter.Levels {
			levels = append(levels, string(l))
		}
		conds = append(conds, "event_level::text = ANY("+arg(&args, levels)+"::text[])")
	}
	if filter.From != nil {
		conds = append(conds, "created_at >= "+arg(&args, *filter.From))
	}
	if filter.To != nil {
		conds = append(conds, "created_at <= "+arg(&args, *filter.To))
	}

	query := "DELETE FROM log_events"
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}

	if _, err := postgres.Conn(ctx, r.pool).Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("delete log_events: %w", err)
	}

	return nil
}
