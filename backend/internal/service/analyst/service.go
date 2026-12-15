package analyst

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
	adminpb "github.com/tousart/factory_analyst/pkg/api/admin"
)

type Service struct {
	analystRepo AnalystRepository
	adminCache  AdminCache
	adminSrv    AdminService
	logEventSrv LogEventService
	txManager   TxManager
}

func NewService(
	analystRepo AnalystRepository,
	adminCache AdminCache,
	adminSrv AdminService,
	logEventSrv LogEventService,
	txManager TxManager,
) *Service {
	return &Service{
		analystRepo: analystRepo,
		adminCache:  adminCache,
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
	// GetCells возвращает карточки ячеек по фильтру, от новых к старым.
	GetCells(ctx context.Context, filter models.CellFilter) ([]models.Cell, error)
	// GetCell возвращает карточку ячейки. found = false, если карточки ячейки нет.
	GetCell(ctx context.Context, cellID int64) (cell models.Cell, found bool, err error)
	// GetMeasurements возвращает все показатели ячейки с названием и единицей.
	GetMeasurements(ctx context.Context, cellID int64) ([]models.CellMeasurement, error)
}

type AdminCache interface {
	// Tolerances возвращает модели с допусками: model_id → модель. Пустой список - все модели.
	Tolerances(modelIDs []int64) map[int64]models.CellModelWithTolerances
}

type AdminService interface {
	// GetModelsV1 возвращает модели ячеек: название и форму.
	GetModelsV1(ctx context.Context, req *adminpb.GetModelsV1Request) (*adminpb.GetModelsV1Response, error)
}

type LogEventService interface {
	// LogEvent пишет событие eventType с текстом message в журнал; kvs - пары ключ-значение: "cell_id", 42, "error", err.
	LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any)
}

type TxManager interface {
	// Do выполняет fn в одной транзакции. Ошибка из fn откатывает транзакцию.
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
