package analyst

import (
	"context"

	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// GetBatchesV1 возвращает порцию партий с числом ячеек по статусам, по убыванию ID партии,
// и курсор следующей порции (пустой, если партий больше нет).
func (s *Service) GetBatchesV1(ctx context.Context, req *pb.GetBatchesV1Request) (*pb.GetBatchesV1Response, error) {
	filter := models.BatchFilter{
		BatchID: req.BatchId,
		Limit:   defaultLimit,
	}

	if req.Limit != nil {
		filter.Limit = int(*req.Limit)
	}

	if req.Cursor != nil {
		batchID, err := decodeBatchCursor(*req.Cursor)
		if err != nil {
			return nil, err
		}
		filter.Cursor = &batchID
	}

	limit := filter.Limit
	// Лишняя партия показывает, есть ли следующая порция.
	filter.Limit++

	batches, err := s.analystRepo.GetBatches(ctx, filter)
	if err != nil {
		return nil, err
	}

	resp := &pb.GetBatchesV1Response{}

	if len(batches) > limit {
		batches = batches[:limit]
		resp.NextCursor = encodeBatchCursor(batches[len(batches)-1].ID)
	}

	resp.Batches = make([]*pb.GetBatchesV1Response_Batch, 0, len(batches))
	for _, b := range batches {
		resp.Batches = append(resp.Batches, &pb.GetBatchesV1Response_Batch{
			Id:            b.ID,
			Total:         b.Total,
			Standard:      b.Standard,
			Defect:        b.Defect,
			NotEnoughData: b.NotEnoughData,
		})
	}

	return resp, nil
}
