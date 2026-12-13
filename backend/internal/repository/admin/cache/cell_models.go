package cache

import (
	"log"

	"github.com/tousart/factory_analyst/internal/models"
)

// CellModels возвращает модели без допусков: model_id → модель.
// Пустой modelIDs - все модели. Неизвестных моделей в ответе нет.
func (c *Cache) CellModels(modelIDs []int64) map[int64]models.CellModel {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(modelIDs) == 0 {
		res := make(map[int64]models.CellModel, len(c.modelsByID))

		for id, m := range c.modelsByID {
			res[id] = m.CellModel
		}

		return res
	}

	res := make(map[int64]models.CellModel, len(modelIDs))

	for _, id := range modelIDs {
		m, ok := c.modelsByID[id]
		if !ok {
			log.Printf("model_id = %d was skipped", id)
			continue
		}

		res[id] = m.CellModel
	}

	return res
}
