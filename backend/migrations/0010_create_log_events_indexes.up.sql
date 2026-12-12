-- Фильтр по времени и курсор (created_at, id) при выборке журнала.
CREATE INDEX log_events_created_at_id_idx ON log_events (created_at, id);
-- Фильтр по типу события за период: выборка журнала и джоба алертов.
CREATE INDEX log_events_event_type_created_at_idx ON log_events (event_type, created_at);
