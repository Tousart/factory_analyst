-- Курсор (created_at, id) при выборке карточек ячеек от новых к старым.
CREATE INDEX cells_created_at_id_idx ON cells (created_at, id);
