package analyst

import (
	"context"
	"fmt"

	"github.com/tousart/factory_analyst/internal/constants/cell_statuses"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// GetCellStatusV1 возвращает уже вычисленный статус ячейки, ничего не пересчитывая.
// Если карточки ячейки нет, статус - NOT_ENOUGH_DATA.
func (s *Service) GetCellStatusV1(ctx context.Context, req *pb.GetCellStatusV1Request) (*pb.GetCellStatusV1Response, error) {
	status, found, err := s.analystRepo.GetCellStatus(ctx, req.GetCellId())
	if err != nil {
		return nil, err
	}

	if !found {
		return &pb.GetCellStatusV1Response{Status: pb.CellStatus_CELL_STATUS_NOT_ENOUGH_DATA}, nil
	}

	pbStatus, ok := cell_statuses.CellStatusModelToProto[status]
	if !ok {
		return nil, fmt.Errorf("unknown cell status %q", status)
	}

	return &pb.GetCellStatusV1Response{Status: pbStatus}, nil
}
