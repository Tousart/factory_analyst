package models

// CellModel - модель ячейки.
type CellModel struct {
	ID         int64      `db:"id"`
	Name       string     `db:"name"`
	FormFactor FormFactor `db:"form_factor"`
}

// FormFactor - форма модели ячейки.
type FormFactor string

const (
	FormFactorCylindrical FormFactor = "CYLINDRICAL"
	FormFactorPouch       FormFactor = "POUCH"
)

// Parameter - конкретный параметр (длина, сопротивление и тд).
type Parameter struct {
	ID    int64          `db:"id"`
	Code  ParameterCode  `db:"code"`
	Name  string         `db:"name"`
	Unit  string         `db:"unit"`
	Group ParameterGroup `db:"param_group"`
}

// ParameterCode - код параметра из справочника.
type ParameterCode string

const (
	ParameterCodeDiameterMm      ParameterCode = "diameter_mm"
	ParameterCodeHeightMm        ParameterCode = "height_mm"
	ParameterCodeLengthMm        ParameterCode = "length_mm"
	ParameterCodeWidthMm         ParameterCode = "width_mm"
	ParameterCodeThicknessMm     ParameterCode = "thickness_mm"
	ParameterCodeMassG           ParameterCode = "mass_g"
	ParameterCodeCellTemperature ParameterCode = "cell_temperature_c"
	ParameterCodeOcvV            ParameterCode = "ocv_v"
	ParameterCodeAcirMohm        ParameterCode = "acir_mohm"
)

// ParameterGroup - группа параметров (габариты, электрические характеристики и тд).
type ParameterGroup string

const (
	ParameterGroupDimensions  ParameterGroup = "DIMENSIONS"
	ParameterGroupTemperature ParameterGroup = "TEMPERATURE"
	ParameterGroupElectrical  ParameterGroup = "ELECTRICAL"
)

// Tolerance - допуск параметра для модели ячейки.
type Tolerance struct {
	ModelID    int64         `db:"model_id"`
	Code       ParameterCode `db:"code"`
	Min        *float64      `db:"min_value"`
	Max        *float64      `db:"max_value"`
	IsRequired bool          `db:"is_required"`
}

// Reference - снимок справочников, который загружается в кэш.
type Reference struct {
	Models     []CellModel
	Tolerances []Tolerance
}
