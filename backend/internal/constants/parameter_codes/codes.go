package parameter_codes

import (
	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// ParameterCodeModelToProto - модель кода параметра по коду из прото.
var ParameterCodeModelToProto = map[models.ParameterCode]sensors.ParameterCode{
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

// ParameterCodeProtoToModel - код параметра из справочника по коду из прото.
var ParameterCodeProtoToModel = map[sensors.ParameterCode]models.ParameterCode{
	sensors.ParameterCode_PARAMETER_CODE_DIAMETER_MM:        models.ParameterCodeDiameterMm,
	sensors.ParameterCode_PARAMETER_CODE_HEIGHT_MM:          models.ParameterCodeHeightMm,
	sensors.ParameterCode_PARAMETER_CODE_LENGTH_MM:          models.ParameterCodeLengthMm,
	sensors.ParameterCode_PARAMETER_CODE_WIDTH_MM:           models.ParameterCodeWidthMm,
	sensors.ParameterCode_PARAMETER_CODE_THICKNESS_MM:       models.ParameterCodeThicknessMm,
	sensors.ParameterCode_PARAMETER_CODE_MASS_G:             models.ParameterCodeMassG,
	sensors.ParameterCode_PARAMETER_CODE_CELL_TEMPERATURE_C: models.ParameterCodeCellTemperature,
	sensors.ParameterCode_PARAMETER_CODE_OCV_V:              models.ParameterCodeOcvV,
	sensors.ParameterCode_PARAMETER_CODE_ACIR_MOHM:          models.ParameterCodeAcirMohm,
}
