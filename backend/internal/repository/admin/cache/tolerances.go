package cache

import (
	"maps"

	"github.com/tousart/factory_analyst/internal/models"
)

// Tolerances возвращает модели с допусками: model_id → модель.
// Пустой modelIDs - все модели. Неизвестных моделей в ответе нет.
func (c *Cache) Tolerances(modelIDs []int64) map[int64]models.CellModelWithTolerances {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(modelIDs) == 0 {
		res := make(map[int64]models.CellModelWithTolerances, len(c.modelsByID))

		maps.Copy(res, c.modelsByID)

		return res
	}

	res := make(map[int64]models.CellModelWithTolerances, len(modelIDs))

	for _, id := range modelIDs {
		m, ok := c.modelsByID[id]
		if !ok {
			continue
		}

		res[id] = m
	}

	return res
}
