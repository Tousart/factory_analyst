package local

import "github.com/tousart/factory_analyst/internal/repository/models"

// Tolerance возвращает допуск показателя для модели.
// false — для этой модели показатель не контролируется.
func (c *Cache) Tolerance(modelID, parameterID int64) (models.Tolerance, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	t, ok := c.tolerances[modelID][parameterID]
	return t, ok
}
