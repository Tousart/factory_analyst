package analyst

import (
	"context"

	"github.com/tousart/factory_analyst/internal/constants/form_factors"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// GetModelsV1 возвращает модели ячеек из кэша справочников: название и форму, без допусков.
// Модели в ответе идут в порядке ID из запроса; неизвестные и повторные ID пропускаются.
// Пустой список ID - все модели, упорядоченные по ID.
func (s *Service) GetModelsV1(ctx context.Context, req *pb.GetModelsV1Request) (*pb.GetModelsV1Response, error) {
	modelsByID := s.adminCache.CellModels(req.GetModelIds())

	modelIDs := responseModelIDs(ctx, s.logEventSrv, req.GetModelIds(), modelsByID)

	resp := &pb.GetModelsV1Response{
		Models: make([]*pb.GetModelsV1Response_Model, 0, len(modelIDs)),
	}

	for _, id := range modelIDs {
		m := modelsByID[id]

		resp.Models = append(resp.Models, &pb.GetModelsV1Response_Model{
			Id:         m.ID,
			Name:       m.Name,
			FormFactor: form_factors.FormFactorModelToProto[m.FormFactor],
		})
	}

	return resp, nil
}
