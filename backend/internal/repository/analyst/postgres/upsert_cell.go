package postgres

import (
	"context"
	"fmt"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/postgres"
)

// UpsertCell создаёт карточку ячейки или обновляет её статус.
// Статус не понижается:
//   - DEFECT записывается поверх любого статуса;
//   - STANDARD - только поверх NOT_ENOUGH_DATA;
//   - NOT_ENOUGH_DATA существующий статус не меняет.
func (r *Repository) UpsertCell(ctx context.Context, cell models.Cell) error {
	_, err := postgres.Conn(ctx, r.pool).Exec(ctx, `
		INSERT INTO cells (id, batch_id, model_id, status, status_set_at)
		VALUES ($1, $2, $3, $4::cell_status,
			CASE WHEN $4::cell_status = 'NOT_ENOUGH_DATA' THEN NULL ELSE now() END)
		ON CONFLICT (id) DO UPDATE SET
			status        = EXCLUDED.status,
			status_set_at = EXCLUDED.status_set_at
		WHERE (EXCLUDED.status = 'DEFECT' AND cells.status <> 'DEFECT')
		   OR (EXCLUDED.status = 'STANDARD' AND cells.status = 'NOT_ENOUGH_DATA')`,
		cell.ID, cell.BatchID, cell.ModelID, string(cell.Status))
	if err != nil {
		return fmt.Errorf("upsert cells: %w", err)
	}

	return nil
}
