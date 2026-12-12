package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetLogEvents возвращает события журнала по фильтру, от новых к старым: по (created_at, id) по убыванию.
// Условия WHERE собираются только из заданных полей фильтра, чтобы запрос шёл по индексам.
func (r *Repository) GetLogEvents(ctx context.Context, filter models.LogEventFilter) ([]models.LogEvent, error) {
	var (
		conds []string
		args  []any
	)

	if filter.Message != nil {
		conds = append(conds, "message = "+arg(&args, *filter.Message))
	}
	if len(filter.Levels) > 0 {
		levels := make([]string, 0, len(filter.Levels))
		for _, l := range filter.Levels {
			levels = append(levels, string(l))
		}
		conds = append(conds, "event_level::text = ANY("+arg(&args, levels)+"::text[])")
	}
	if len(filter.EventTypes) > 0 {
		types := make([]string, 0, len(filter.EventTypes))
		for _, t := range filter.EventTypes {
			types = append(types, string(t))
		}
		conds = append(conds, "event_type = ANY("+arg(&args, types)+"::text[])")
	}
	if filter.From != nil {
		conds = append(conds, "created_at >= "+arg(&args, *filter.From))
	}
	if filter.To != nil {
		conds = append(conds, "created_at <= "+arg(&args, *filter.To))
	}
	if filter.Cursor != nil {
		conds = append(conds, fmt.Sprintf("(created_at, id) < (%s, %s)",
			arg(&args, filter.Cursor.CreatedAt), arg(&args, filter.Cursor.ID)))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT id, created_at, event_level, event_type, message, attributes
		FROM log_events
		%s
		ORDER BY created_at DESC, id DESC
		LIMIT %s`,
		where, arg(&args, filter.Limit))

	rows, err := postgres.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("select log_events: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.LogEvent])
	if err != nil {
		return nil, fmt.Errorf("scan log_events: %w", err)
	}

	return res, nil
}

// arg добавляет аргумент запроса в args и возвращает его плейсхолдер ($1, $2...).
func arg(args *[]any, v any) string {
	*args = append(*args, v)
	return fmt.Sprintf("$%d", len(*args))
}
