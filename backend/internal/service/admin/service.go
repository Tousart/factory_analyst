package admin

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
)

type Service struct {
	adminRepo  AdminRepository
	adminCache AdminCache
}

func NewService(
	adminRepo AdminRepository,
	adminCache AdminCache,
) *Service {
	return &Service{
		adminRepo:  adminRepo,
		adminCache: adminCache,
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
	// Tolerances возвращает модели с допусками: model_id → модель.
	Tolerances(modelIDs []int64) map[int64]models.CellModelWithTolerances
	// CellModels возвращает модели без допусков: model_id → модель.
	CellModels(modelIDs []int64) map[int64]models.CellModel
}
