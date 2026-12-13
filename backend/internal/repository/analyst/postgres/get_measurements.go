package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// GetMeasurements возвращает все показатели ячейки с названием и единицей из справочника parameters,
// в порядке ID показателя.
func (r *Repository) GetMeasurements(ctx context.Context, cellID int64) ([]models.CellMeasurement, error) {
	rows, err := postgres.Conn(ctx, r.pool).Query(ctx, `
		SELECT p.code, p.name, p.unit, m.value, m.in_tolerance, m.measured_at
		FROM measurements m
		JOIN parameters p ON p.id = m.parameter_id
		WHERE m.cell_id = $1
		ORDER BY p.id`,
		cellID)
	if err != nil {
		return nil, fmt.Errorf("select measurements: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.CellMeasurement])
	if err != nil {
		return nil, fmt.Errorf("scan measurements: %w", err)
	}

	return res, nil
}
