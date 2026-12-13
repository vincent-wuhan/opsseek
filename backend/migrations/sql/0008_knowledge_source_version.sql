CREATE OR REPLACE FUNCTION set_knowledge_source_metadata() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    provider_id text;
    model_name text;
    source_type text;
    base_url text;
    dataset_id text;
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

    source_type := COALESCE(NEW.config->>'source_type', 'local');
    provider_id := COALESCE(NEW.config->>'embedding_provider_id', '');
    model_name := COALESCE(NEW.config->>'embedding_model', '');
    base_url := COALESCE(NEW.config->>'base_url', '');
    dataset_id := COALESCE(NEW.config->>'dataset_id', '');
    documents := COALESCE(NEW.config->'documents', '[]'::jsonb);
    document_count := CASE WHEN source_type = 'local' AND jsonb_typeof(documents) = 'array' THEN jsonb_array_length(documents) ELSE 0 END;

    NEW.knowledge_embedding_provider_id := provider_id;
    NEW.knowledge_embedding_model := model_name;
    NEW.knowledge_document_count := document_count;
    NEW.knowledge_source_hash := encode(digest(
        jsonb_build_object('source_type', source_type, 'base_url', base_url, 'dataset_id', dataset_id, 'provider', provider_id, 'model', model_name, 'documents', documents)::text,
        'sha256'
    ), 'hex');
    RETURN NEW;
END;
$$;

UPDATE resources SET config = config WHERE kind = 'KnowledgeBase';
