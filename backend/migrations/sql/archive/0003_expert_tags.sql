ALTER TABLE experts
    ADD COLUMN tags jsonb NOT NULL DEFAULT '[]'::jsonb,
    ADD CONSTRAINT experts_tags_check CHECK (jsonb_typeof(tags) = 'array');

UPDATE experts
   SET tags = config->'tags'
 WHERE jsonb_typeof(config->'tags') = 'array';
