package admin

import (
	"context"
	"fmt"
)

// Reload перечитывает справочники из БД и перезаписывает кэш.
func (s *Service) Reload(ctx context.Context) error {
	ref, err := s.adminRepo.LoadReference(ctx)
	if err != nil {
		return fmt.Errorf("load reference: %w", err)
	}

	s.adminCache.Replace(ref)

	return nil
}
