package analyst

import (
	"context"
	"slices"

	"github.com/tousart/factory_analyst/internal/constants/parameter_codes"
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// GetTolerancesV1 возвращает допуски моделей из кэша справочников.
// Модели в ответе идут в порядке ID из запроса; неизвестные и повторные ID пропускаются.
// Пустой список ID - все модели, упорядоченные по ID.
func (s *Service) GetTolerancesV1(ctx context.Context, req *pb.GetTolerancesV1Request) (*pb.GetTolerancesV1Response, error) {
	modelsByID := s.adminCache.Tolerances(req.GetModelIds())

	modelIDs := responseModelIDs(ctx, s.logEventSrv, req.GetModelIds(), modelsByID)

	resp := &pb.GetTolerancesV1Response{
		Models: make([]*pb.GetTolerancesV1Response_Model, 0, len(modelIDs)),
	}

	for _, id := range modelIDs {
		m := modelsByID[id]

		model := &pb.GetTolerancesV1Response_Model{
			Id:         m.CellModel.ID,
			Name:       m.CellModel.Name,
			Tolerances: make([]*pb.GetTolerancesV1Response_Model_Tolerance, 0, len(m.Tolerances)),
		}

		for _, t := range m.Tolerances {
			model.Tolerances = append(model.Tolerances, &pb.GetTolerancesV1Response_Model_Tolerance{
				Code:     parameter_codes.ParameterCodeModelToProto[t.Code],
				Name:     t.Name,
				Unit:     t.Unit,
				MinValue: t.Min,
				MaxValue: t.Max,
			})
		}

		resp.Models = append(resp.Models, model)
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
