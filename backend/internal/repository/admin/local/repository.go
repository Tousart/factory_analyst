package local

import (
	"sync"

	"github.com/tousart/factory_analyst/internal/models"
)

// Cache хранит справочники в памяти: модели и их допуски.
// Читать можно из любого числа горутин; Replace подменяет данные целиком.
type Cache struct {
	mu sync.RWMutex

	modelsByID map[int64]models.CellModel
	// tolerances: model_id → допуски модели.
	tolerances map[int64][]models.Tolerance
}

func NewCache() *Cache {
	return &Cache{
		modelsByID: map[int64]models.CellModel{},
		tolerances: map[int64][]models.Tolerance{},
	}
}
