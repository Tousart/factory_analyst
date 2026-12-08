package cache

import (
	"log"

	"github.com/tousart/factory_analyst/internal/models"
)

// CellModels возвращает модели ячеек по их ID.
func (c *Cache) CellModels(ids []int64) []models.CellModel {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cellModels := make([]models.CellModel, 0, len(ids))

	for _, id := range ids {
		var (
			cellModel models.CellModel
			ok        bool
		)

		if cellModel, ok = c.modelsByID[id]; !ok {
			log.Printf("model_id = %d for cell not found", id)
			continue
		}

		cellModels = append(cellModels, cellModel)
	}

	return cellModels
}
