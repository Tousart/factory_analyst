package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetMeasurementChecks возвращает все показатели ячейки: код и результат проверки по допуску.
func (r *Repository) GetMeasurementChecks(ctx context.Context, cellID int64) ([]models.MeasurementCheck, error) {
	rows, err := postgres.Conn(ctx, r.pool).Query(ctx, `
		SELECT p.code, m.in_tolerance
		FROM measurements m
		JOIN parameters p ON p.id = m.parameter_id
		WHERE m.cell_id = $1`,
		cellID)
	if err != nil {
		return nil, fmt.Errorf("select measurements: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.MeasurementCheck])
	if err != nil {
		return nil, fmt.Errorf("scan measurements: %w", err)
	}

	return res, nil
}
