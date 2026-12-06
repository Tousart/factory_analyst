package cache

import (
	"sync"

	"github.com/tousart/factory_analyst/internal/models"
)

// Cache хранит справочники в памяти: модели и их допуски.
// Читать можно из любого числа горутин; Replace подменяет данные целиком.
type Cache struct {
	mu sync.RWMutex

	// modelsByID - модели ячеек по model_id.
	modelsByID map[int64]models.CellModel
	// tolerances - допуски моделей по model_id.
	tolerances map[int64][]models.Tolerance
}

func NewCache() *Cache {
	return &Cache{
		modelsByID: map[int64]models.CellModel{},
		tolerances: map[int64][]models.Tolerance{},
	}
}
