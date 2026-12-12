package log_event

import (
	"context"
	"log/slog"
	"time"

	"github.com/tousart/factory_analyst/internal/models"
)

// LogEvent пишет событие eventType в stdout и в журнал событий в БД.
// kvs - пары ключ-значение, как в slog: "cell_id", 42, "error", err. Ключи и значения попадают в attributes.
// Ошибка записи в БД не возвращается, а выводится в stdout: из-за журнала не должна падать основная операция.
func (s *Service) LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, kvs ...any) {
	record := slog.NewRecord(time.Now(), slogLevel(level), string(eventType), 0)
	record.Add(kvs...)

	if s.stdout.Enabled(ctx, record.Level) {
		_ = s.stdout.Handler().Handle(ctx, record)
	}

	// TODO: на время разработки события INFO в БД не сохраняются, только выводятся в stdout.
	if level == models.EventLevelInfo {
		return
	}

	event := models.LogEvent{
		CreatedAt:  record.Time,
		Level:      level,
		EventType:  eventType,
		Attributes: attributes(record),
	}

	// Событие пишется и после отмены запроса: ошибки часто логируются как раз в этот момент.
	if err := s.logEventRepo.AddLogEvent(context.WithoutCancel(ctx), event); err != nil {
		s.stdout.ErrorContext(ctx, "failed to write log event", "event_type", eventType, "error", err)
	}
}

// slogLevel переводит уровень журнала событий в уровень slog.
func slogLevel(level models.EventLevel) slog.Level {
	switch level {
	case models.EventLevelError:
		return slog.LevelError
	case models.EventLevelWarning:
		return slog.LevelWarn
	case models.EventLevelInfo:
		return slog.LevelInfo
	default:
		return slog.LevelInfo
	}
}
