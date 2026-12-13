UPDATE resources
SET config = jsonb_set(config, '{source_type}', COALESCE(config->'source_type', '"local"'::jsonb), true),
    schema_version = 2
WHERE kind = 'KnowledgeBase';

UPDATE resource_schemas
SET version = 2,
    schema = '{
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "required": ["source_type"],
      "properties": {
        "source_type": {"type": "string", "enum": ["local", "dify"], "title": "知识来源", "default": "local"},
        "embedding_provider_id": {"type": "string", "title": "向量模型 Provider ID", "description": "本地托管文档使用的 embedding Provider。"},
        "embedding_model": {"type": "string", "title": "向量模型", "description": "模型需声明 embedding 能力并支持 1536 维输出。"},
        "documents": {"type": "array", "title": "托管文档", "items": {"type": "object", "required": ["id", "content"], "properties": {"id": {"type": "string", "maxLength": 200, "minLength": 1}, "title": {"type": "string", "maxLength": 500}, "content": {"type": "string", "maxLength": 200000, "minLength": 1}, "metadata": {"type": "object"}, "updated_at": {"type": "string", "format": "date-time"}, "source_uri": {"type": "string", "maxLength": 2000}}, "additionalProperties": false}, "maxItems": 10000},
        "base_url": {"type": "string", "format": "uri", "title": "Dify API 根地址", "description": "例如 https://api.dify.ai/v1。"},
        "dataset_id": {"type": "string", "title": "Dify Dataset ID"},
        "api_key": {"type": "string", "title": "Dify Dataset API Key", "sensitive": true},
        "search_method": {"type": "string", "enum": ["hybrid_search", "semantic_search", "keyword_search", "full_text_search"], "title": "检索方式", "default": "hybrid_search"},
        "top_k": {"type": "integer", "title": "返回片段数", "minimum": 1, "maximum": 20, "default": 5},
        "score_threshold_enabled": {"type": "boolean", "title": "启用相关度阈值", "default": false},
        "score_threshold": {"type": "number", "title": "相关度阈值", "minimum": 0, "maximum": 1, "default": 0.5}
      },
      "additionalProperties": false
    }'::jsonb
WHERE kind = 'KnowledgeBase' AND version = 1;
