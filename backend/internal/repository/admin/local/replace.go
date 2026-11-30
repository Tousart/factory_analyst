package local

import "github.com/tousart/factory_analyst/internal/repository/models"

// Replace перезаписывает кэш новым снимком справочников.
// Мапы строятся без блокировки, под мьютексом только подменяются,
// поэтому читатели почти не ждут.
func (c *Cache) Replace(ref models.Reference) {
	modelsByName := make(map[string]models.CellModel, len(ref.Models))
	for _, m := range ref.Models {
		modelsByName[m.Name] = m
	}

	paramsByCode := make(map[string]models.Parameter, len(ref.Parameters))
	for _, p := range ref.Parameters {
		paramsByCode[p.Code] = p
	}

	tolerances := make(map[int64]map[int64]models.Tolerance)
	for _, t := range ref.Tolerances {
		if tolerances[t.ModelID] == nil {
			tolerances[t.ModelID] = map[int64]models.Tolerance{}
		}
		tolerances[t.ModelID][t.ParameterID] = t
	}

	c.mu.Lock()
	c.modelsByName = modelsByName
	c.paramsByCode = paramsByCode
	c.tolerances = tolerances
	c.mu.Unlock()
}
