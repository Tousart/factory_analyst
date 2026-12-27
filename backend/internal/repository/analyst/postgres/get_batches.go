package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetBatches возвращает партии с числом ячеек по статусам, по убыванию ID партии.
// Условия WHERE собираются только из заданных полей фильтра, чтобы запрос шёл по индексу (batch_id, status).
func (r *Repository) GetBatches(ctx context.Context, filter models.BatchFilter) ([]models.BatchStats, error) {
	var (
		conds []string
		args  []any
	)

	if filter.BatchID != nil {
		conds = append(conds, "batch_id = "+arg(&args, *filter.BatchID))
	}
	if filter.Cursor != nil {
		conds = append(conds, "batch_id < "+arg(&args, *filter.Cursor))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT
			batch_id AS id,
			count(*) AS total,
			count(*) FILTER (WHERE status = 'STANDARD') AS standard,
			count(*) FILTER (WHERE status = 'DEFECT') AS defect,
			count(*) FILTER (WHERE status = 'NOT_ENOUGH_DATA') AS not_enough_data
		FROM cells
		%s
		GROUP BY batch_id
		ORDER BY batch_id DESC
		LIMIT %s`,
		where, arg(&args, filter.Limit))

	rows, err := postgres.Conn(ctx, r.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("select batches: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.BatchStats])
	if err != nil {
		return nil, fmt.Errorf("scan batches: %w", err)
	}

	return res, nil
}
