package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// UpsertMeasurements сохраняет показатели ячейки. parameter_id подставляется по коду показателя.
// Повторный показатель перезаписывается, кроме двух случаев:
//   - сохранённый показатель вне допуска: брак и значение, давшее его, остаются;
//   - пришёл показатель без допуска (in_tolerance = NULL) поверх известного результата.
func (r *Repository) UpsertMeasurements(ctx context.Context, cellID int64, measurements []models.Measurement) error {
	codes := make([]string, 0, len(measurements))
	values := make([]float64, 0, len(measurements))
	inTolerance := make([]*bool, 0, len(measurements))
	measuredAt := make([]time.Time, 0, len(measurements))

	for _, m := range measurements {
		codes = append(codes, string(m.Code))
		values = append(values, m.Value)
		inTolerance = append(inTolerance, m.InTolerance)
		measuredAt = append(measuredAt, m.MeasuredAt)
	}

	// Строки, не обновлённые из-за WHERE, не попадают в число затронутых,
	// поэтому неизвестные коды проверяются по числу найденных в parameters.
	var found int
	err := postgres.Conn(ctx, r.pool).QueryRow(ctx, `
		WITH input AS (
			SELECT p.id AS parameter_id, m.value, m.in_tolerance, m.measured_at
			FROM unnest($2::text[], $3::float8[], $4::bool[], $5::timestamptz[])
				AS m (code, value, in_tolerance, measured_at)
			JOIN parameters p ON p.code = m.code
		), upserted AS (
			INSERT INTO measurements (cell_id, parameter_id, value, in_tolerance, measured_at)
			SELECT $1, parameter_id, value, in_tolerance, measured_at
			FROM input
			ON CONFLICT (cell_id, parameter_id) DO UPDATE SET
				value        = EXCLUDED.value,
				in_tolerance = EXCLUDED.in_tolerance,
				measured_at  = EXCLUDED.measured_at
			WHERE measurements.in_tolerance IS NOT FALSE
			  AND NOT (EXCLUDED.in_tolerance IS NULL AND measurements.in_tolerance IS NOT NULL)
		)
		SELECT count(*) FROM input`,
		cellID, codes, values, inTolerance, measuredAt).Scan(&found)
	if err != nil {
		return fmt.Errorf("upsert measurements: %w", err)
	}

	if found != len(measurements) {
		return fmt.Errorf("upsert measurements: found %d of %d parameter codes", found, len(measurements))
	}

	return nil
}
