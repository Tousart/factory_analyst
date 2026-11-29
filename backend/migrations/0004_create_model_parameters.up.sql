CREATE TABLE model_parameters (
    model_id     bigint           NOT NULL REFERENCES cell_models (id) ON DELETE CASCADE,
    parameter_id bigint           NOT NULL REFERENCES parameters (id),
    min_value    double precision,
    max_value    double precision,
    is_required  boolean          NOT NULL DEFAULT true,
    PRIMARY KEY (model_id, parameter_id),
    CHECK (min_value IS NULL OR max_value IS NULL OR min_value <= max_value)
);
