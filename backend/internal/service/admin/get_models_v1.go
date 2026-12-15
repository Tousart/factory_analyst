package admin

import (
	"context"
	"slices"

	"github.com/tousart/factory_analyst/internal/constants/form_factors"
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/admin"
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

// responseModelIDs возвращает порядок моделей в ответе:
// ID из запроса без неизвестных и повторов, а для пустого запроса - все найденные ID по возрастанию.
// Пропуск неизвестного ID пишется в журнал событий.
func responseModelIDs[M any](
	ctx context.Context,
	logEventSrv LogEventService,
	requested []int64,
	found map[int64]M,
) []int64 {
	res := make([]int64, 0, len(found))

	if len(requested) == 0 {
		for id := range found {
			res = append(res, id)
		}
		slices.Sort(res)
		return res
	}

	seen := make(map[int64]struct{}, len(found))
	for _, id := range requested {
		if _, ok := found[id]; !ok {
			logEventSrv.LogEvent(ctx, models.EventLevelInfo, models.EventTypeSuccess, "unknown model skipped", "model_id", id)
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		res = append(res, id)
	}

	return res
}
