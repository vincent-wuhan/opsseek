CREATE TABLE engine_execution_evidence (
    id text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    execution_id text NOT NULL REFERENCES engine_executions(execution_id) ON DELETE CASCADE,
    scope_id text NOT NULL,
    evidence_type text NOT NULL,
    source text NOT NULL,
    resource_id text REFERENCES resources(id) ON DELETE CASCADE,
    observation_id text,
    call_id text NOT NULL DEFAULT '',
    call_sequence integer NOT NULL DEFAULT 0,
    error_code text NOT NULL DEFAULT '',
    knowledge_base_id text,
    document_id text,
    chunk_id text,
    source_uri text,
    position_start integer,
    position_end integer,
    score double precision,
    status text NOT NULL CHECK (status IN ('succeeded','failed','cancelled')),
    collected_at timestamptz NOT NULL,
    summary text NOT NULL,
    content jsonb NOT NULL,
    untrusted boolean NOT NULL DEFAULT true,
    partial boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX engine_execution_evidence_execution_idx
    ON engine_execution_evidence (execution_id, created_at, id);

ALTER TABLE inspection_runs ADD COLUMN execution_ids text[] NOT NULL DEFAULT '{}';
ALTER TABLE inspection_runs ADD COLUMN evidence_ids text[] NOT NULL DEFAULT '{}'::text[];
ALTER TABLE inspection_run_targets ADD COLUMN execution_id text NOT NULL DEFAULT '';
ALTER TABLE inspection_run_targets ADD COLUMN evidence_ids text[] NOT NULL DEFAULT '{}';
ALTER TABLE diagnosis_sessions ADD COLUMN require_coverage boolean NOT NULL DEFAULT false;
ALTER TABLE diagnosis_runs ADD COLUMN target_states jsonb NOT NULL DEFAULT '[]';
