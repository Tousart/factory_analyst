package local

import "github.com/tousart/factory_analyst/internal/models"

// Tolerances возвращает допуски моделей: model_id → допуски модели.
// Пустой modelIDs - все модели. Неизвестных моделей в ответе нет,
// модель без допусков есть с пустым списком.
// Слайсы общие с кэшем, изменять их нельзя.
func (c *Cache) Tolerances(modelIDs []int64) map[int64][]models.Tolerance {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(modelIDs) == 0 {
		res := make(map[int64][]models.Tolerance, len(c.modelsByID))
		for id := range c.modelsByID {
			res[id] = c.tolerances[id]
		}
		return res
	}

	res := make(map[int64][]models.Tolerance, len(modelIDs))
	for _, id := range modelIDs {
		if _, ok := c.modelsByID[id]; ok {
			res[id] = c.tolerances[id]
		}
	}
	return res
}
