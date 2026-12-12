package cache

import "github.com/tousart/factory_analyst/internal/models"

// Replace перезаписывает кэш новым снимком справочников.
func (c *Cache) Replace(ref models.Reference) {
	modelsByID := make(map[int64]models.CellModelWithTolerances, len(ref.Models))
	for _, m := range ref.Models {
		modelsByID[m.ID] = m
	}

	c.mu.Lock()
	c.modelsByID = modelsByID
	c.mu.Unlock()
}
