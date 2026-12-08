package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetCellStatus возвращает статус ячейки. found = false, если карточки ячейки нет.
func (r *Repository) GetCellStatus(ctx context.Context, cellID int64) (status models.CellStatus, found bool, err error) {
	err = postgres.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT status
		FROM cells
		WHERE id = $1`,
		cellID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("select cell status: %w", err)
	}

	return status, true, nil
}
