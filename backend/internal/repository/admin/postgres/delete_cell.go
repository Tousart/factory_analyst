package postgres

import (
	"context"
	"fmt"

	"github.com/tousart/factory_analyst/pkg/postgres"
)

// DeleteCell удаляет карточку ячейки. Показатели ячейки удаляются каскадом (measurements.cell_id ON DELETE CASCADE).
// Несуществующая ячейка не ошибка.
func (r *Repository) DeleteCell(ctx context.Context, cellID int64) error {
	if _, err := postgres.Conn(ctx, r.pool).Exec(ctx, `DELETE FROM cells WHERE id = $1`, cellID); err != nil {
		return fmt.Errorf("delete cells: %w", err)
	}

	return nil
}
