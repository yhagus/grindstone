-- +goose Up
-- Keep the words as typed in either language. The existing keys of
-- project_identifiers and work_item_keys serve exact lookups, including aliases.
CREATE INDEX projects_search_idx ON projects USING gin (to_tsvector('simple', name));
CREATE INDEX project_nodes_search_idx ON project_nodes USING gin (to_tsvector('simple', name));
CREATE INDEX users_search_idx ON users USING gin (to_tsvector('simple', name));
CREATE INDEX cycles_search_idx ON cycles USING gin (to_tsvector('simple', name));
CREATE INDEX modules_search_idx ON modules USING gin (to_tsvector('simple', name));
CREATE INDEX saved_views_search_idx ON saved_views USING gin (to_tsvector('simple', name));
CREATE INDEX work_items_search_idx ON work_items USING gin (to_tsvector('simple', title)) WHERE deletion_id IS NULL;

CREATE INDEX pages_search_idx ON pages USING gin (to_tsvector('simple', title)) WHERE deletion_id IS NULL;
CREATE INDEX comments_search_idx ON work_item_comments USING gin (to_tsvector('simple', body)) WHERE deleted_at IS NULL;

-- A document can exceed the size and position limits of a single tsvector.
-- Index overlapping sections and keep just their offsets beside the index.
CREATE TABLE page_search_parts (
    page_id uuid NOT NULL REFERENCES page_texts (page_id) ON DELETE CASCADE,
    start_at integer NOT NULL,
    words tsvector NOT NULL,
    PRIMARY KEY (page_id, start_at)
);

-- +goose StatementBegin
CREATE FUNCTION index_page_text(page uuid, body text) RETURNS void LANGUAGE sql AS $$
    INSERT INTO page_search_parts (page_id, start_at, words)
    SELECT page, pos, to_tsvector('simple', substr(body, pos, 8400))
    FROM generate_series(1, length(body), 8192) AS pos;
$$;
-- +goose StatementEnd
SELECT index_page_text(page_id, text) FROM page_texts;
CREATE INDEX page_search_words_idx ON page_search_parts USING gin (words);

-- +goose StatementBegin
CREATE FUNCTION replace_page_search_parts() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM page_search_parts WHERE page_id = NEW.page_id;
    PERFORM index_page_text(NEW.page_id, NEW.text);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER page_search AFTER INSERT OR UPDATE OF text ON page_texts
    FOR EACH ROW EXECUTE FUNCTION replace_page_search_parts();

-- +goose Down
DROP TRIGGER page_search ON page_texts;
DROP FUNCTION replace_page_search_parts();
DROP FUNCTION index_page_text(uuid, text);
DROP TABLE page_search_parts;
DROP INDEX comments_search_idx;
DROP INDEX pages_search_idx;
DROP INDEX work_items_search_idx;
DROP INDEX saved_views_search_idx;
DROP INDEX modules_search_idx;
DROP INDEX cycles_search_idx;
DROP INDEX users_search_idx;
DROP INDEX project_nodes_search_idx;
DROP INDEX projects_search_idx;
