package postgres

import (
	"context"
	"fmt"

	"github.com/tousart/factory_analyst/internal/models"
)

// AddLogEvent записывает событие в журнал.
// Запрос идёт напрямую через пул, а не через postgres.Conn: событие не должно попасть
// в транзакцию из контекста, иначе оно пропадёт вместе с её откатом (например, событие об ошибке БД).
func (r *Repository) AddLogEvent(ctx context.Context, event models.LogEvent) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO log_events (created_at, event_level, event_type, message, attributes)
		VALUES ($1, $2::event_level, $3, $4, $5)`,
		event.CreatedAt, string(event.Level), string(event.EventType), event.Message, event.Attributes)
	if err != nil {
		return fmt.Errorf("insert log_events: %w", err)
	}

	return nil
}
