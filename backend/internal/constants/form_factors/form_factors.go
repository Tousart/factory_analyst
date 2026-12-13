package form_factors

import (
	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// FormFactorModelToProto - форма ячейки из прото по форме из БД.
var FormFactorModelToProto = map[models.FormFactor]sensors.CellType{
	models.FormFactorCylindrical: sensors.CellType_CELL_TYPE_CYLINDRICAL,
	models.FormFactorPouch:       sensors.CellType_CELL_TYPE_POUCH,
}
