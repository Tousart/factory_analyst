package models

// CellModel — модель ячейки из таблицы cell_models.
type CellModel struct {
	ID         int64      `db:"id"`
	Name       string     `db:"name"`
	FormFactor FormFactor `db:"form_factor"`
}

type FormFactor string

const (
	FormFactorCylindrical FormFactor = "CYLINDRICAL"
	FormFactorPouch       FormFactor = "POUCH"
)

// Parameter — контролируемый показатель из таблицы parameters.
type Parameter struct {
	ID    int64          `db:"id"`
	Code  string         `db:"code"`
	Name  string         `db:"name"`
	Unit  string         `db:"unit"`
	Group ParameterGroup `db:"param_group"`
}

type ParameterGroup string

const (
	ParameterGroupDimensions  ParameterGroup = "DIMENSIONS"
	ParameterGroupTemperature ParameterGroup = "TEMPERATURE"
	ParameterGroupElectrical  ParameterGroup = "ELECTRICAL"
)

// Tolerance — допуск показателя для модели из таблицы model_parameters.
// Min и Max равны nil, если соответствующей границы нет.
type Tolerance struct {
	ModelID     int64    `db:"model_id"`
	ParameterID int64    `db:"parameter_id"`
	Min         *float64 `db:"min_value"`
	Max         *float64 `db:"max_value"`
	IsRequired  bool     `db:"is_required"`
}

// Reference — полный снимок справочников, который загружается в кэш.
type Reference struct {
	Models     []CellModel
	Parameters []Parameter
	Tolerances []Tolerance
}
