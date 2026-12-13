ALTER TABLE resources
    ADD COLUMN knowledge_source_hash text NOT NULL DEFAULT '',
    ADD COLUMN knowledge_embedding_provider_id text NOT NULL DEFAULT '',
    ADD COLUMN knowledge_embedding_model text NOT NULL DEFAULT '',
    ADD COLUMN knowledge_document_count integer NOT NULL DEFAULT 0 CHECK (knowledge_document_count >= 0);

CREATE FUNCTION set_knowledge_source_metadata() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    provider_id text;
    model_name text;
    document_count integer;
    documents jsonb;
BEGIN
    IF NEW.kind <> 'KnowledgeBase' THEN
        NEW.knowledge_source_hash := '';
        NEW.knowledge_embedding_provider_id := '';
        NEW.knowledge_embedding_model := '';
        NEW.knowledge_document_count := 0;
        RETURN NEW;
    END IF;

    provider_id := COALESCE(NEW.config->>'embedding_provider_id', '');
    model_name := COALESCE(NEW.config->>'embedding_model', '');
    documents := COALESCE(NEW.config->'documents', '[]'::jsonb);
    document_count := CASE WHEN jsonb_typeof(documents) = 'array' THEN jsonb_array_length(documents) ELSE 0 END;

    NEW.knowledge_embedding_provider_id := provider_id;
    NEW.knowledge_embedding_model := model_name;
    NEW.knowledge_document_count := document_count;
    NEW.knowledge_source_hash := encode(digest(
        jsonb_build_object('provider', provider_id, 'model', model_name, 'documents', documents)::text,
        'sha256'
    ), 'hex');
    RETURN NEW;
END;
$$;

CREATE TRIGGER resources_knowledge_source_metadata
    BEFORE INSERT OR UPDATE OF kind, config ON resources
    FOR EACH ROW EXECUTE FUNCTION set_knowledge_source_metadata();

UPDATE resources SET config = config WHERE kind = 'KnowledgeBase';
