package admin

import (
	"context"
	"fmt"
)

// Reload перечитывает справочники из БД и перезаписывает кэш.
// Если чтение не удалось, кэш остаётся прежним.
func (s *Service) Reload(ctx context.Context) error {
	ref, err := s.adminRepo.LoadReference(ctx)
	if err != nil {
		return fmt.Errorf("load reference: %w", err)
	}

	s.cache.Replace(ref)

	return nil
}
