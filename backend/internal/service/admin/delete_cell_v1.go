package admin

import (
	"context"
	"fmt"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

// DeleteCellV1 удаляет карточку ячейки и все её показатели. Нужна для тестирования.
func (s *Service) DeleteCellV1(ctx context.Context, req *pb.DeleteCellV1Request) error {
	if err := s.adminRepo.DeleteCell(ctx, req.GetCellId()); err != nil {
		return fmt.Errorf("delete cell %d: %w", req.GetCellId(), err)
	}

	return nil
}
