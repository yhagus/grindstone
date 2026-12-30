-- +goose Up
-- The private project or restricted folder that decided who could reach a published page then, next to its
-- audience_id, which is a page. The link is closed while another one decides. Nobody recorded it before, so a page that is
-- in such a place now has to be published again.
ALTER TABLE publications ADD COLUMN place_audience_id uuid;
ALTER TABLE publications ADD CONSTRAINT publications_place_audience_check CHECK (place_audience_id IS NULL OR page_id IS NOT NULL);

-- +goose Down
ALTER TABLE publications DROP COLUMN place_audience_id;
