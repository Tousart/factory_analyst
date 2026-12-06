package admin

import (
	"context"
	"fmt"
)

// Reload перечитывает справочники из БД и перезаписывает кэш.
// Если чтение не удалось или в справочнике есть код показателя,
// которого нет в контракте, кэш остаётся прежним.
func (s *Service) Reload(ctx context.Context) error {
	ref, err := s.adminRepo.LoadReference(ctx)
	if err != nil {
		return fmt.Errorf("load reference: %w", err)
	}

	for _, t := range ref.Tolerances {
		if _, ok := pbParameterCodes[t.Code]; !ok {
			return fmt.Errorf("parameter code %q of model %d is not in contract", t.Code, t.ModelID)
		}
	}

	s.cache.Replace(ref)

	return nil
}
