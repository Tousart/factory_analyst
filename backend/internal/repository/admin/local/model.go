package local

import "github.com/tousart/factory_analyst/internal/models"

// Model возвращает модель ячейки по ID из сообщения.
func (c *Cache) Model(id int64) (models.CellModel, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	m, ok := c.modelsByID[id]
	return m, ok
}
