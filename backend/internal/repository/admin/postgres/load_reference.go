package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/tousart/factory_analyst/internal/repository/models"
)

// LoadReference читает все справочники одной транзакцией,
// чтобы модели, показатели и допуски были согласованы между собой.
func (r *Repository) LoadReference(ctx context.Context) (models.Reference, error) {
	var ref models.Reference

	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		var err error

		ref.Models, err = loadModels(ctx, tx)
		if err != nil {
			return err
		}

		ref.Parameters, err = loadParameters(ctx, tx)
		if err != nil {
			return err
		}

		ref.Tolerances, err = loadTolerances(ctx, tx)
		return err
	})
	if err != nil {
		return models.Reference{}, err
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

func loadParameters(ctx context.Context, tx pgx.Tx) ([]models.Parameter, error) {
	rows, err := tx.Query(ctx, `SELECT id, code, name, unit, param_group::text AS param_group FROM parameters`)
	if err != nil {
		return nil, fmt.Errorf("select parameters: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Parameter])
	if err != nil {
		return nil, fmt.Errorf("scan parameters: %w", err)
	}

	return res, nil
}

func loadTolerances(ctx context.Context, tx pgx.Tx) ([]models.Tolerance, error) {
	rows, err := tx.Query(ctx, `
		SELECT model_id, parameter_id, min_value, max_value, is_required
		FROM model_parameters`)
	if err != nil {
		return nil, fmt.Errorf("select model_parameters: %w", err)
	}

	res, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Tolerance])
	if err != nil {
		return nil, fmt.Errorf("scan model_parameters: %w", err)
	}

	return res, nil
}
