package admin

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
)

type Service struct {
	adminRepo AdminRepository
	cache     ReferenceCache
}

func NewService(
	adminRepo AdminRepository,
	cache ReferenceCache,
) *Service {
	return &Service{
		adminRepo: adminRepo,
		cache:     cache,
	}
}

type AdminRepository interface {
	LoadReference(ctx context.Context) (models.Reference, error)
}

type ReferenceCache interface {
	Replace(ref models.Reference)
	Tolerances(modelIDs []int64) map[int64][]models.Tolerance
}
