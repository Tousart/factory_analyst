package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetCells возвращает карточки ячеек по фильтру, от новых к старым: по (created_at, id) по убыванию.
// Условия WHERE собираются только из заданных полей фильтра, чтобы запрос шёл по индексам.
func (r *Repository) GetCells(ctx context.Context, filter models.CellFilter) ([]models.Cell, error) {
	var (
		conds []string
		args  []any
	)

	if filter.CellID != nil {
		conds = append(conds, "id = "+arg(&args, *filter.CellID))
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
		SELECT id, batch_id, model_id, status::text AS status, status_set_at, created_at
		FROM cells
		%s
		ORDER BY created_at DESC, id DESC
		LIMIT %s`,
		where, arg(&args, filter.Limit))

	rows, err := postgres.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("select cells: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Cell])
	if err != nil {
		return nil, fmt.Errorf("scan cells: %w", err)
	}

	return res, nil
}

// arg добавляет аргумент запроса в args и возвращает его плейсхолдер ($1, $2...).
func arg(args *[]any, v any) string {
	*args = append(*args, v)
	return fmt.Sprintf("$%d", len(*args))
}
