package analyst

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
	adminpb "github.com/tousart/factory_analyst/pkg/api/admin"
)

type Service struct {
	analystRepo AnalystRepository
	adminSrv    AdminService
	txManager   TxManager
}

func NewService(
	analystRepo AnalystRepository,
	adminSrv AdminService,
	txManager TxManager,
) *Service {
	return &Service{
		analystRepo: analystRepo,
		adminSrv:    adminSrv,
		txManager:   txManager,
	}
}

type AnalystRepository interface {
	// UpsertCell создаёт карточку ячейки или обновляет её статус без понижения.
	UpsertCell(ctx context.Context, cell models.Cell) error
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

type TxManager interface {
	// Do выполняет fn в одной транзакции. Ошибка из fn откатывает транзакцию.
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
