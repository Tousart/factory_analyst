CREATE TABLE cells (
    id            bigint      PRIMARY KEY,
    batch_id      bigint      NOT NULL,
    model_id      bigint      NOT NULL REFERENCES cell_models (id),
    status        cell_status NOT NULL DEFAULT 'NOT_ENOUGH_DATA',
    status_set_at timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now()
);
