package admin

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
)

type Service struct {
	adminRepo   AdminRepository
	adminCache  AdminCache
	logEventSrv LogEventService
}

func NewService(
	adminRepo AdminRepository,
	adminCache AdminCache,
	logEventSrv LogEventService,
) *Service {
	return &Service{
		adminRepo:   adminRepo,
		adminCache:  adminCache,
		logEventSrv: logEventSrv,
	}
}

type AdminRepository interface {
	// LoadReference читает справочники из БД.
	LoadReference(ctx context.Context) (models.Reference, error)
	// DeleteCell удаляет карточку ячейки и её показатели.
	DeleteCell(ctx context.Context, cellID int64) error
}

type AdminCache interface {
	// Replace перезаписывает кэш справочников.
	Replace(ref models.Reference)
}

type LogEventService interface {
	// LogEvent пишет событие eventType с текстом message в журнал; kvs - пары ключ-значение: "model_id", 42, "error", err.
	LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any)
}
