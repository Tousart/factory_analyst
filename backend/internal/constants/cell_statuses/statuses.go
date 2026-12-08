package cell_statuses

import (
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// CellStatusModelToProto - статус ячейки из прото по статусу из БД.
var CellStatusModelToProto = map[models.CellStatus]pb.CellStatus{
	models.CellStatusNotEnoughData: pb.CellStatus_CELL_STATUS_NOT_ENOUGH_DATA,
	models.CellStatusDefect:        pb.CellStatus_CELL_STATUS_DEFECT,
	models.CellStatusStandard:      pb.CellStatus_CELL_STATUS_STANDARD,
}
