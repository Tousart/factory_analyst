package analyst

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
	adminpb "github.com/tousart/factory_analyst/pkg/api/admin"
)

type Service struct {
	analystRepo AnalystRepository
	adminSrv    AdminService
	logEventSrv LogEventService
	txManager   TxManager
}

func NewService(
	analystRepo AnalystRepository,
	adminSrv AdminService,
	logEventSrv LogEventService,
	txManager TxManager,
) *Service {
	return &Service{
		analystRepo: analystRepo,
		adminSrv:    adminSrv,
		logEventSrv: logEventSrv,
		txManager:   txManager,
	}
}

type AnalystRepository interface {
	// UpsertCell создаёт карточку ячейки или обновляет её статус без понижения.
	// changed = true, если карточка создана или её статус изменился.
	UpsertCell(ctx context.Context, cell models.Cell) (changed bool, err error)
	// UpsertMeasurements сохраняет показатели ячейки.
	UpsertMeasurements(ctx context.Context, cellID int64, measurements []models.Measurement) error
	// GetMeasurementChecks возвращает все показатели ячейки: код и результат проверки по допуску.
	GetMeasurementChecks(ctx context.Context, cellID int64) ([]models.MeasurementCheck, error)
	// GetCellStatus возвращает статус ячейки. found = false, если карточки ячейки нет.
	GetCellStatus(ctx context.Context, cellID int64) (status models.CellStatus, found bool, err error)
}

type AdminService interface {
	// GetTolerancesV1 возвращает допуски моделей.
	GetTolerancesV1(ctx context.Context, req *adminpb.GetTolerancesV1Request) (*adminpb.GetTolerancesV1Response, error)
}

type LogEventService interface {
	// LogEvent пишет событие eventType с текстом message в журнал; kvs - пары ключ-значение: "cell_id", 42, "error", err.
	LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any)
}

type TxManager interface {
	// Do выполняет fn в одной транзакции. Ошибка из fn откатывает транзакцию.
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
