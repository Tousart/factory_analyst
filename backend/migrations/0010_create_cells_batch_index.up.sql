-- Число ячеек по статусам в каждой партии и курсор batch_id при выборке партий.
CREATE INDEX cells_batch_id_status_idx ON cells (batch_id, status);
