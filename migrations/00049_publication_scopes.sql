-- +goose Up
-- The private project or restricted folder that decided who could reach a published page then, next to its
-- audience_id, which is a page. The link is closed while another one decides. Nobody recorded it before, so a page that is
-- in such a place now has to be published again.
ALTER TABLE publications ADD COLUMN place_audience_id uuid;
ALTER TABLE publications ADD CONSTRAINT publications_place_audience_check CHECK (place_audience_id IS NULL OR page_id IS NOT NULL);

-- The custom fields that the public sees through a view, by ID and in order, because its definition names them by keys that another
-- field can take over. NULL for none. A view with such fields that was published before has to be published again.
ALTER TABLE publications ADD COLUMN view_fields jsonb;
ALTER TABLE publications ADD CONSTRAINT publications_view_fields_check CHECK (view_fields IS NULL OR view_id IS NOT NULL AND withdrawn_at IS NULL);

-- form_shape also says from now on what each question takes from its custom field. Nobody knows what these said when
-- somebody published the form, so the link to a form with such a question is closed until it is published again. A migration that
-- changes the type or the config of custom_fields has to rewrite form_shape too.

-- +goose Down
ALTER TABLE publications DROP COLUMN view_fields;
ALTER TABLE publications DROP COLUMN place_audience_id;
