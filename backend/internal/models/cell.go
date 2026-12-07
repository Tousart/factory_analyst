package models

import "time"

// Cell - карточка ячейки.
type Cell struct {
	ID      int64      `db:"id"`
	BatchID int64      `db:"batch_id"`
	ModelID int64      `db:"model_id"`
	Status  CellStatus `db:"status"`
	// StatusSetAt - когда статус стал окончательным. nil, пока статус NOT_ENOUGH_DATA.
	StatusSetAt *time.Time `db:"status_set_at"`
}

// CellStatus - статус ячейки.
type CellStatus string

const (
	CellStatusNotEnoughData CellStatus = "NOT_ENOUGH_DATA"
	CellStatusDefect        CellStatus = "DEFECT"
	CellStatusStandard      CellStatus = "STANDARD"
)

// Measurement - показатель ячейки для записи в БД.
type Measurement struct {
	Code  ParameterCode
	Value float64
	// InTolerance равен nil, если у модели нет допуска по этому показателю.
	InTolerance *bool
	MeasuredAt  time.Time
}

// MeasurementCheck - результат проверки показателя ячейки по допуску.
type MeasurementCheck struct {
	Code ParameterCode `db:"code"`
	// InTolerance равен nil, если у модели нет допуска по этому показателю.
	InTolerance *bool `db:"in_tolerance"`
}
