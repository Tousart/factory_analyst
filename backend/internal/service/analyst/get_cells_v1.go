package analyst

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tousart/factory_analyst/internal/constants/cell_statuses"
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// defaultLimit - сколько ячеек или партий отдаётся, если limit в запросе не задан.
const defaultLimit = 20

// GetCellsV1 возвращает порцию карточек ячеек, от новых к старым,
// и курсор следующей порции (пустой, если ячеек больше нет).
func (s *Service) GetCellsV1(ctx context.Context, req *pb.GetCellsV1Request) (*pb.GetCellsV1Response, error) {
	filter := models.CellFilter{
		CellID: req.CellId,
		Limit:  defaultLimit,
	}

	if req.Limit != nil {
		filter.Limit = int(*req.Limit)
	}

	if req.Cursor != nil {
		c, err := decodeCursor(*req.Cursor)
		if err != nil {
			return nil, err
		}
		filter.Cursor = &c
	}

	limit := filter.Limit
	// Лишняя карточка показывает, есть ли следующая порция.
	filter.Limit++

	cells, err := s.analystRepo.GetCells(ctx, filter)
	if err != nil {
		return nil, err
	}

	resp := &pb.GetCellsV1Response{}

	if len(cells) > limit {
		cells = cells[:limit]
		last := cells[len(cells)-1]
		resp.NextCursor = encodeCursor(models.CellCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	resp.Cells = make([]*pb.Cell, 0, len(cells))
	for _, c := range cells {
		pbCell, err := cellToProto(c)
		if err != nil {
			return nil, err
		}
		resp.Cells = append(resp.Cells, pbCell)
	}

	return resp, nil
}

// cellToProto переводит карточку ячейки в ответ ручки.
func cellToProto(c models.Cell) (*pb.Cell, error) {
	pbStatus, ok := cell_statuses.CellStatusModelToProto[c.Status]
	if !ok {
		return nil, fmt.Errorf("cell %d: unknown cell status %q", c.ID, c.Status)
	}

	return &pb.Cell{
		Id:        c.ID,
		BatchId:   c.BatchID,
		ModelId:   c.ModelID,
		Status:    pbStatus,
		CreatedAt: timestamppb.New(c.CreatedAt),
	}, nil
}
