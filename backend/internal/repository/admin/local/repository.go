package local

import (
	"sync"

	"github.com/tousart/factory_analyst/internal/repository/models"
)

// Cache хранит справочники в памяти: модели, показатели и допуски.
// Читать можно из любого числа горутин; Replace подменяет данные целиком.
type Cache struct {
	mu sync.RWMutex

	modelsByName map[string]models.CellModel
	paramsByCode map[string]models.Parameter
	// tolerances: model_id → parameter_id → допуск.
	tolerances map[int64]map[int64]models.Tolerance
}

func NewCache() *Cache {
	return &Cache{
		modelsByName: map[string]models.CellModel{},
		paramsByCode: map[string]models.Parameter{},
		tolerances:   map[int64]map[int64]models.Tolerance{},
	}
}
