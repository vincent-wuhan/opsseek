ALTER TABLE experts ADD COLUMN identifier text;

WITH normalized AS (
    SELECT id,
           scope_id,
           COALESCE(
               NULLIF(trim(both '-' FROM regexp_replace(lower(COALESCE(config->>'identifier', name)), '[^a-z0-9_-]+', '-', 'g')), ''),
               'expert-' || left(replace(id::text, '-', ''), 8)
           ) AS base_identifier
      FROM experts
), ranked AS (
    SELECT id,
           base_identifier,
           row_number() OVER (PARTITION BY scope_id, lower(base_identifier) ORDER BY id) AS duplicate_number
      FROM normalized
)
UPDATE experts AS expert
   SET identifier = CASE
       WHEN ranked.duplicate_number = 1 THEN ranked.base_identifier
       ELSE ranked.base_identifier || '-' || left(replace(expert.id::text, '-', ''), 8)
   END
  FROM ranked
 WHERE expert.id = ranked.id;

ALTER TABLE experts ALTER COLUMN identifier SET NOT NULL;
ALTER TABLE experts ADD CONSTRAINT experts_identifier_check
    CHECK (length(btrim(identifier)) BETWEEN 1 AND 200);
ALTER TABLE experts ADD CONSTRAINT experts_identifier_no_whitespace
    CHECK (identifier !~ '[[:space:]]');

CREATE UNIQUE INDEX experts_scope_identifier_unique
    ON experts (scope_id, lower(identifier))
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX skills_scope_name_unique
    ON skills (scope_id, lower(name))
    WHERE deleted_at IS NULL;
