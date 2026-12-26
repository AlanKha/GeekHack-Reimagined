-- +goose Up

-- Weight A for titles and C for bodies: with ts_rank's default weights one title
-- match outranks a body match. The vectors are generated, so they cannot go stale.
ALTER TABLE threads ADD COLUMN title_tsv tsvector NOT NULL
    GENERATED ALWAYS AS (setweight(to_tsvector('english', title), 'A')) STORED;
ALTER TABLE posts ADD COLUMN content_tsv tsvector NOT NULL
    GENERATED ALWAYS AS (setweight(to_tsvector('english', content), 'C')) STORED;

-- fastupdate off: every search would otherwise scan the pending list linearly.
CREATE INDEX threads_title_tsv_idx ON threads USING gin (title_tsv) WITH (fastupdate = off) WHERE deleted_at IS NULL;
CREATE INDEX posts_content_tsv_idx ON posts USING gin (content_tsv) WITH (fastupdate = off) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX posts_content_tsv_idx;
DROP INDEX threads_title_tsv_idx;
ALTER TABLE posts DROP COLUMN content_tsv;
ALTER TABLE threads DROP COLUMN title_tsv;
