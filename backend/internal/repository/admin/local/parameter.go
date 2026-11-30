package local

import "github.com/tousart/factory_analyst/internal/repository/models"

// Parameter возвращает показатель по коду (имени поля в proto).
func (c *Cache) Parameter(code string) (models.Parameter, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	p, ok := c.paramsByCode[code]
	return p, ok
}
