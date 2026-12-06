package admin

import (
	"context"
	"slices"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

// GetTolerancesV1 возвращает допуски моделей из кэша справочников.
// Пустой список ID - все модели. Модели в ответе упорядочены по ID.
func (s *Service) GetTolerancesV1(_ context.Context, req *pb.GetTolerancesV1Request) (*pb.GetTolerancesV1Response, error) {
	tolerancesByModel := s.cache.Tolerances(req.GetModelIds())

	modelIDs := make([]int64, 0, len(tolerancesByModel))
	for id := range tolerancesByModel {
		modelIDs = append(modelIDs, id)
	}
	slices.Sort(modelIDs)

	resp := &pb.GetTolerancesV1Response{
		Models: make([]*pb.GetTolerancesV1Response_Model, 0, len(modelIDs)),
	}
	for _, id := range modelIDs {
		tolerances := tolerancesByModel[id]

		model := &pb.GetTolerancesV1Response_Model{
			Id:         id,
			Tolerances: make([]*pb.GetTolerancesV1Response_Model_Tolerance, 0, len(tolerances)),
		}
		for _, t := range tolerances {
			model.Tolerances = append(model.Tolerances, &pb.GetTolerancesV1Response_Model_Tolerance{
				// Все коды из кэша есть в pbParameterCodes: это проверяет Reload.
				Code:       pbParameterCodes[t.Code],
				MinValue:   t.Min,
				MaxValue:   t.Max,
				IsRequired: t.IsRequired,
			})
		}

		resp.Models = append(resp.Models, model)
	}

	return resp, nil
}
