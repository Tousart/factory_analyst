package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetCell возвращает карточку ячейки. found = false, если карточки ячейки нет.
func (r *Repository) GetCell(ctx context.Context, cellID int64) (cell models.Cell, found bool, err error) {
	rows, err := postgres.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, batch_id, model_id, status::text AS status, status_set_at, created_at
		FROM cells
		WHERE id = $1`,
		cellID)
	if err != nil {
		return models.Cell{}, false, fmt.Errorf("select cell: %w", err)
	}

	cell, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.Cell])
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Cell{}, false, nil
	}
	if err != nil {
		return models.Cell{}, false, fmt.Errorf("scan cell: %w", err)
	}

	return cell, true, nil
}
