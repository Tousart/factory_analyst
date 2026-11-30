package local

import "github.com/tousart/factory_analyst/internal/repository/models"

// Model возвращает модель ячейки по названию из сообщения.
func (c *Cache) Model(name string) (models.CellModel, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	m, ok := c.modelsByName[name]
	return m, ok
}
