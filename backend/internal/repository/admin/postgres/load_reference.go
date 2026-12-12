package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/tousart/factory_analyst/internal/models"
)

// toleranceRow - строка допуска из БД. В отличие от models.Tolerance несёт model_id:
// по нему допуски раскладываются по моделям.
type toleranceRow struct {
	ModelID int64                `db:"model_id"`
	Code    models.ParameterCode `db:"code"`
	Name    string               `db:"name"`
	Unit    string               `db:"unit"`
	Min     *float64             `db:"min_value"`
	Max     *float64             `db:"max_value"`
}

// LoadReference читает модели и допуски одной транзакцией,
// чтобы они были согласованы между собой, и раскладывает допуски по моделям.
func (r *Repository) LoadReference(ctx context.Context) (models.Reference, error) {
	var (
		cellModels []models.CellModel
		tolerances []toleranceRow
	)

	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		var err error

		cellModels, err = loadModels(ctx, tx)
		if err != nil {
			return err
		}

		tolerances, err = loadTolerances(ctx, tx)
		return err
	})
	if err != nil {
		return models.Reference{}, err
	}

	tolerancesByModel := make(map[int64][]models.Tolerance, len(cellModels))
	for _, t := range tolerances {
		tolerancesByModel[t.ModelID] = append(tolerancesByModel[t.ModelID], models.Tolerance{
			Code: t.Code,
			Name: t.Name,
			Unit: t.Unit,
			Min:  t.Min,
			Max:  t.Max,
		})
	}

	ref := models.Reference{
		Models: make([]models.CellModelWithTolerances, 0, len(cellModels)),
	}
	for _, m := range cellModels {
		ref.Models = append(ref.Models, models.CellModelWithTolerances{
			ID:         m.ID,
			Name:       m.Name,
			Tolerances: tolerancesByModel[m.ID],
		})
	}

	return ref, nil
}

func loadModels(ctx context.Context, tx pgx.Tx) ([]models.CellModel, error) {
	rows, err := tx.Query(ctx, `SELECT id, name, form_factor::text AS form_factor FROM cell_models`)
	if err != nil {
		return nil, fmt.Errorf("select cell_models: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.CellModel])
	if err != nil {
		return nil, fmt.Errorf("scan cell_models: %w", err)
	}

	return res, nil
}

// loadTolerances читает допуски вместе с кодом, названием и единицей показателя.
// Допуски модели идут в порядке ID показателя.
func loadTolerances(ctx context.Context, tx pgx.Tx) ([]toleranceRow, error) {
	rows, err := tx.Query(ctx, `
		SELECT t.model_id, p.code, p.name, p.unit, t.min_value, t.max_value
		FROM tolerances t
		JOIN parameters p ON p.id = t.parameter_id
		ORDER BY t.model_id, p.id`)
	if err != nil {
		return nil, fmt.Errorf("select tolerances: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[toleranceRow])
	if err != nil {
		return nil, fmt.Errorf("scan tolerances: %w", err)
	}

	return res, nil
}
