package models

// BatchStats - партия и число её ячеек по статусам.
type BatchStats struct {
	ID            int64 `db:"id"`
	Total         int64 `db:"total"`
	Standard      int64 `db:"standard"`
	Defect        int64 `db:"defect"`
	NotEnoughData int64 `db:"not_enough_data"`
}

// BatchFilter - какие партии прочитать. Пустое поле - без фильтра.
type BatchFilter struct {
	// BatchID - ID партии, точное совпадение.
	BatchID *int64
	// Cursor - ID последней отданной партии: читаются партии с меньшим ID.
	Cursor *int64
	Limit  int
}
