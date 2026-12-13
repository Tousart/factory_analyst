package log_event

import (
	"context"
	"log/slog"

	"github.com/tousart/factory_analyst/internal/models"
)

// Service - журнал событий: пишет события в stdout и в БД.
type Service struct {
	logEventRepo LogEventRepository
	// stdout - логгер, выводящий события в stdout.
	stdout *slog.Logger
}

func NewService(
	logEventRepo LogEventRepository,
	stdout *slog.Logger,
) *Service {
	return &Service{
		logEventRepo: logEventRepo,
		stdout:       stdout,
	}
}

type LogEventRepository interface {
	// AddLogEvent записывает событие в журнал.
	AddLogEvent(ctx context.Context, event models.LogEvent) error
	// GetLogEvents возвращает события журнала по фильтру, от новых к старым.
	GetLogEvents(ctx context.Context, filter models.LogEventFilter) ([]models.LogEvent, error)
	// DeleteLogEvents удаляет события журнала по фильтру.
	DeleteLogEvents(ctx context.Context, filter models.LogEventDeleteFilter) error
}
