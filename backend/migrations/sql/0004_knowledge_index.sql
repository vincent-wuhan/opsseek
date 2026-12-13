DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'vector') THEN
        RAISE EXCEPTION 'pgvector must be installed before OpsSeek migrations';
    END IF;
END
$$;

CREATE TABLE knowledge_indexes (
    knowledge_base_id text PRIMARY KEY REFERENCES resources(id) ON DELETE CASCADE,
    source_hash text NOT NULL,
    provider_id text NOT NULL REFERENCES providers(id) ON DELETE RESTRICT,
    model_name text NOT NULL,
    generation_id uuid,
    status text NOT NULL CHECK (status IN ('pending','indexing','ready','failed')),
    document_count integer NOT NULL DEFAULT 0 CHECK (document_count >= 0),
    chunk_count integer NOT NULL DEFAULT 0 CHECK (chunk_count >= 0),
    error_message text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE knowledge_index_jobs (
    knowledge_base_id text PRIMARY KEY REFERENCES resources(id) ON DELETE CASCADE,
    source_hash text NOT NULL,
    generation_id uuid,
    next_chunk integer NOT NULL DEFAULT 0 CHECK (next_chunk >= 0),
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','leased','succeeded','failed')),
    attempt integer NOT NULL DEFAULT 0 CHECK (attempt >= 0),
    max_attempts integer NOT NULL DEFAULT 5 CHECK (max_attempts BETWEEN 1 AND 10),
    lease_owner text NOT NULL DEFAULT '',
    lease_expires_at timestamptz,
    available_at timestamptz NOT NULL DEFAULT now(),
    error_message text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX knowledge_index_jobs_claim_idx
    ON knowledge_index_jobs(status, available_at, updated_at)
    WHERE status IN ('queued','leased');

CREATE TABLE knowledge_chunks (
    generation_id uuid NOT NULL,
    knowledge_base_id text NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    chunk_id text NOT NULL,
    document_id text NOT NULL,
    ordinal integer NOT NULL CHECK (ordinal >= 0),
    title text NOT NULL DEFAULT '',
    content text NOT NULL,
    source_uri text NOT NULL DEFAULT '',
    position_start integer NOT NULL CHECK (position_start >= 0),
    position_end integer NOT NULL CHECK (position_end >= position_start),
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    terms text[] NOT NULL,
    embedding public.vector(1536) NOT NULL,
    updated_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (generation_id, knowledge_base_id, chunk_id)
);

CREATE INDEX knowledge_chunks_terms_idx ON knowledge_chunks USING gin(terms);
CREATE INDEX knowledge_chunks_metadata_idx ON knowledge_chunks USING gin(metadata);
CREATE INDEX knowledge_chunks_embedding_idx
    ON knowledge_chunks USING hnsw (embedding public.vector_cosine_ops)
    WITH (m = 16, ef_construction = 64);

CREATE INDEX knowledge_chunks_generation_idx
    ON knowledge_chunks(generation_id, knowledge_base_id, document_id);
CREATE INDEX knowledge_chunks_orphan_cleanup_idx ON knowledge_chunks(created_at);
