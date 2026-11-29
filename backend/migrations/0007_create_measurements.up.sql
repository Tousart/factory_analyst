CREATE TABLE measurements (
    cell_id      text             NOT NULL REFERENCES cells (id) ON DELETE CASCADE,
    parameter_id bigint           NOT NULL REFERENCES parameters (id),
    value        double precision NOT NULL,
    in_tolerance boolean,
    measured_at  timestamptz      NOT NULL,
    PRIMARY KEY (cell_id, parameter_id)
);
