package cache

import "github.com/tousart/factory_analyst/internal/models"

// Replace перезаписывает кэш новым снимком справочников.
func (c *Cache) Replace(ref models.Reference) {
	modelsByID := make(map[int64]models.CellModel, len(ref.Models))
	for _, m := range ref.Models {
		modelsByID[m.ID] = m
	}

	tolerances := make(map[int64][]models.Tolerance, len(ref.Models))
	for _, t := range ref.Tolerances {
		tolerances[t.ModelID] = append(tolerances[t.ModelID], t)
	}

	c.mu.Lock()
	c.modelsByID = modelsByID
	c.tolerances = tolerances
	c.mu.Unlock()
}
