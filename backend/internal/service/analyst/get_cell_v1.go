package analyst

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tousart/factory_analyst/internal/constants/form_factors"
	"github.com/tousart/factory_analyst/internal/constants/parameter_codes"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// GetCellV1 возвращает карточку ячейки с названием и формой модели из кэша справочников
// и всеми полученными показателями. Если карточки нет - NotFound.
// Если модели нет в кэше (справочники не перечитаны после её добавления), название и форма пустые.
func (s *Service) GetCellV1(ctx context.Context, req *pb.GetCellV1Request) (*pb.GetCellV1Response, error) {
	cell, found, err := s.analystRepo.GetCell(ctx, req.GetCellId())
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, status.Errorf(codes.NotFound, "cell %d not found", req.GetCellId())
	}

	measurements, err := s.analystRepo.GetMeasurements(ctx, cell.ID)
	if err != nil {
		return nil, err
	}

	pbCell, err := cellToProto(cell)
	if err != nil {
		return nil, err
	}

	resp := &pb.GetCellV1Response{
		Cell:         pbCell,
		Measurements: make([]*pb.GetCellV1Response_Measurement, 0, len(measurements)),
	}

	if model, ok := s.adminCache.CellModels([]int64{cell.ModelID})[cell.ModelID]; ok {
		resp.ModelName = model.Name
		resp.FormFactor = form_factors.FormFactorModelToProto[model.FormFactor]
	}

	for _, m := range measurements {
		resp.Measurements = append(resp.Measurements, &pb.GetCellV1Response_Measurement{
			Code:        parameter_codes.ParameterCodeModelToProto[m.Code],
			Name:        m.Name,
			Unit:        m.Unit,
			Value:       m.Value,
			InTolerance: m.InTolerance,
			MeasuredAt:  timestamppb.New(m.MeasuredAt),
		})
	}

	return resp, nil
}
