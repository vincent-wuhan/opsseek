CREATE TABLE inspection_run_targets (
    run_id text NOT NULL REFERENCES inspection_runs(id) ON DELETE CASCADE,
    resource_id text NOT NULL REFERENCES resources(id) ON DELETE RESTRICT,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed','not_checked','cancelled','forbidden')),
    tool_calls integer NOT NULL DEFAULT 0 CHECK (tool_calls >= 0),
    error_code text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (run_id, resource_id)
);

CREATE INDEX inspection_run_targets_status_idx ON inspection_run_targets (run_id, status);
