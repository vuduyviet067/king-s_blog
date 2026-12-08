-- +goose Up
-- Extensions shared by the whole project.
-- unaccent: accent-insensitive Vietnamese full-text search (blog, Phase 2).
-- pg_trgm:  fuzzy matching / similarity search.
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose Down
DROP EXTENSION IF EXISTS pg_trgm;
DROP EXTENSION IF EXISTS unaccent;
