package cache

import (
	"sync"

	"github.com/tousart/factory_analyst/internal/models"
)

// Cache хранит справочники в памяти: модели вместе с их допусками.
// Читать можно из любого числа горутин; Replace подменяет данные целиком.
type Cache struct {
	mu sync.RWMutex

	// modelsByID - модели ячеек с допусками по model_id.
	modelsByID map[int64]models.CellModelWithTolerances
}

func NewCache() *Cache {
	return &Cache{
		modelsByID: map[int64]models.CellModelWithTolerances{},
	}
}
