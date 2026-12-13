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
	// CreatedAt - когда карточка создана. Заполняется только при чтении из БД.
	CreatedAt time.Time `db:"created_at"`
}

// CellFilter - какие карточки ячеек прочитать. Пустое поле - без фильтра.
type CellFilter struct {
	// CellID - ID ячейки, точное совпадение.
	CellID *int64
	// Cursor - позиция, после которой (в порядке от новых к старым) читаются ячейки.
	Cursor *CellCursor
	Limit  int
}

// CellCursor - позиция карточки ячейки при чтении от новых к старым.
type CellCursor struct {
	CreatedAt time.Time
	ID        int64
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

// CellMeasurement - сохранённый показатель ячейки с названием и единицей из справочника parameters.
type CellMeasurement struct {
	Code  ParameterCode `db:"code"`
	Name  string        `db:"name"`
	Unit  string        `db:"unit"`
	Value float64       `db:"value"`
	// InTolerance равен nil, если у модели нет допуска по этому показателю.
	InTolerance *bool     `db:"in_tolerance"`
	MeasuredAt  time.Time `db:"measured_at"`
}

// MeasurementCheck - результат проверки показателя ячейки по допуску.
type MeasurementCheck struct {
	Code ParameterCode `db:"code"`
	// InTolerance равен nil, если у модели нет допуска по этому показателю.
	InTolerance *bool `db:"in_tolerance"`
}
