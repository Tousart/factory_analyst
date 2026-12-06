package admin

import (
	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// pbParameterCodes - соответствие кода показателя из справочника коду в контракте.
// Новый показатель добавляется сюда вместе со значением в sensors.ParameterCode.
var pbParameterCodes = map[models.ParameterCode]sensors.ParameterCode{
	models.ParameterCodeDiameterMm:      sensors.ParameterCode_PARAMETER_CODE_DIAMETER_MM,
	models.ParameterCodeHeightMm:        sensors.ParameterCode_PARAMETER_CODE_HEIGHT_MM,
	models.ParameterCodeLengthMm:        sensors.ParameterCode_PARAMETER_CODE_LENGTH_MM,
	models.ParameterCodeWidthMm:         sensors.ParameterCode_PARAMETER_CODE_WIDTH_MM,
	models.ParameterCodeThicknessMm:     sensors.ParameterCode_PARAMETER_CODE_THICKNESS_MM,
	models.ParameterCodeMassG:           sensors.ParameterCode_PARAMETER_CODE_MASS_G,
	models.ParameterCodeCellTemperature: sensors.ParameterCode_PARAMETER_CODE_CELL_TEMPERATURE_C,
	models.ParameterCodeOcvV:            sensors.ParameterCode_PARAMETER_CODE_OCV_V,
	models.ParameterCodeAcirMohm:        sensors.ParameterCode_PARAMETER_CODE_ACIR_MOHM,
}
