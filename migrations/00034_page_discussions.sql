-- +goose Up
-- Pages have discussions like work items, in the same tables. Exactly one of item_id and page_id names
-- the subject. A foreign key with a column that is NULL checks nothing, so each has keys of its own.
ALTER TABLE work_item_comments
    ALTER COLUMN item_id DROP NOT NULL,
    ADD COLUMN page_id uuid,
    ADD CONSTRAINT work_item_comments_subject_check CHECK (num_nonnulls(item_id, page_id) = 1),
    ADD UNIQUE (workspace_id, page_id, id),
    ADD FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    ADD FOREIGN KEY (workspace_id, page_id, root_id) REFERENCES work_item_comments (workspace_id, page_id, id) ON DELETE CASCADE;
CREATE INDEX work_item_comments_page_threads_idx ON work_item_comments (workspace_id, page_id, (pinned_at IS NOT NULL) DESC, created_at DESC, id DESC)
    WHERE root_id IS NULL AND page_id IS NOT NULL;

ALTER TABLE comment_assignments
    ALTER COLUMN item_id DROP NOT NULL,
    ADD COLUMN page_id uuid,
    ADD CONSTRAINT comment_assignments_subject_check CHECK (num_nonnulls(item_id, page_id) = 1),
    ADD FOREIGN KEY (workspace_id, page_id, comment_id) REFERENCES work_item_comments (workspace_id, page_id, id) ON DELETE CASCADE;

ALTER TABLE comment_conversions
    ALTER COLUMN item_id DROP NOT NULL,
    ADD COLUMN page_id uuid,
    ADD CONSTRAINT comment_conversions_subject_check CHECK (num_nonnulls(item_id, page_id) = 1),
    ADD FOREIGN KEY (workspace_id, page_id, comment_id) REFERENCES work_item_comments (workspace_id, page_id, id) ON DELETE CASCADE;

-- Who gets the updates of a page, like work_item_subscriptions.
CREATE TABLE page_subscriptions (
    workspace_id uuid NOT NULL,
    page_id uuid NOT NULL,
    user_id uuid NOT NULL,
    is_following boolean NOT NULL,
    PRIMARY KEY (page_id, user_id),
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX page_subscriptions_page_idx ON page_subscriptions (workspace_id, page_id);
CREATE INDEX page_subscriptions_user_idx ON page_subscriptions (workspace_id, user_id);
INSERT INTO page_subscriptions (workspace_id, page_id, user_id, is_following)
SELECT pages.workspace_id, pages.id, pages.owner_id, true
FROM pages
JOIN workspace_memberships ON workspace_memberships.workspace_id = pages.workspace_id AND workspace_memberships.user_id = pages.owner_id;

ALTER TABLE notifications
    ADD COLUMN page_id uuid,
    DROP CONSTRAINT notifications_source_check,
    ADD CONSTRAINT notifications_source_check CHECK (CASE num_nonnulls(item_id, page_id) WHEN 0 THEN reminder_id IS NOT NULL AND comment_id IS NULL AND activity_id IS NULL
        WHEN 1 THEN item_id IS NOT NULL OR activity_id IS NULL ELSE false END),
    ADD FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    ADD FOREIGN KEY (workspace_id, page_id, comment_id) REFERENCES work_item_comments (workspace_id, page_id, id) ON DELETE CASCADE;
CREATE INDEX notifications_page_idx ON notifications (workspace_id, page_id) WHERE page_id IS NOT NULL;

-- The kind comment stands for one on a page as well.
ALTER TABLE reminders
    ADD COLUMN page_id uuid,
    DROP CONSTRAINT reminders_source_check,
    ADD CONSTRAINT reminders_source_check CHECK (source IN ('work_item', 'page', 'comment')),
    DROP CONSTRAINT reminders_reference_check,
    ADD CONSTRAINT reminders_reference_check CHECK (CASE source
        WHEN 'work_item' THEN page_id IS NULL AND comment_id IS NULL
        WHEN 'page' THEN item_id IS NULL AND comment_id IS NULL
        WHEN 'comment' THEN num_nonnulls(item_id, page_id) <= 1
        ELSE num_nonnulls(item_id, page_id, comment_id) = 0 END),
    ADD FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE SET NULL (page_id);
CREATE INDEX reminders_page_idx ON reminders (workspace_id, page_id) WHERE page_id IS NOT NULL;

-- The pieces of text on pages to which something refers: a thread, or a work item that somebody created
-- from the text. The client makes a key for each of these creations, so a repeated request finds the work item of
-- the first one. item_id is NULL once that is purged, and the key stays used.
CREATE TABLE page_passages (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    page_id uuid NOT NULL,
    comment_id uuid UNIQUE,
    creation_key uuid,
    item_id uuid,
    -- What was selected. It stays whatever becomes of the page.
    quote text NOT NULL,
    -- Yjs relative positions around each piece of the passage, as [{"start": "<Base64>", "end": "<Base64>"}].
    anchors jsonb NOT NULL,
    -- The passage and what stood around it when it was last found. They find a passage again whose
    -- block was written anew, which ends the anchors.
    text text NOT NULL,
    text_before text NOT NULL,
    text_after text NOT NULL,
    -- On how many sides all of that has to be there, so that no other place with the same words is taken for the
    -- passage. With 0 only the anchors find it.
    known_by_sides smallint NOT NULL CHECK (known_by_sides BETWEEN 0 AND 2),
    UNIQUE (page_id, creation_key),
    CHECK (num_nonnulls(comment_id, creation_key) = 1),
    CHECK (item_id IS NULL OR creation_key IS NOT NULL),
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, page_id, comment_id) REFERENCES work_item_comments (workspace_id, page_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (item_id)
);
CREATE INDEX page_passages_page_idx ON page_passages (workspace_id, page_id);
CREATE UNIQUE INDEX page_passages_item_idx ON page_passages (workspace_id, item_id);

-- The mentions that a page had when a worker last read it, by the Yjs ID of their nodes, so each new
-- one tells its person once. user_id is what somebody wrote, and can be anything.
CREATE TABLE page_mentions (
    page_id uuid NOT NULL REFERENCES page_documents (page_id) ON DELETE CASCADE,
    client_id bigint NOT NULL,
    clock bigint NOT NULL,
    user_id uuid NOT NULL,
    PRIMARY KEY (page_id, client_id, clock)
);
-- Whether page_mentions has those of the page. The mentions of a page from before are no news.
ALTER TABLE page_texts ADD COLUMN mentions_known boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE page_texts DROP COLUMN mentions_known;
DROP TABLE page_mentions;
DROP TABLE page_passages;
-- The former code cannot tell what any of these is about. A reminder of a page becomes one that stands alone.
DELETE FROM outbox_events WHERE kind = 'page.mentioned';
DELETE FROM notifications WHERE page_id IS NOT NULL;
DELETE FROM work_item_comments WHERE page_id IS NOT NULL;
UPDATE reminders SET source = NULL, page_id = NULL, comment_id = NULL WHERE page_id IS NOT NULL OR source = 'page';
ALTER TABLE reminders
    DROP CONSTRAINT reminders_reference_check,
    ADD CONSTRAINT reminders_reference_check CHECK (source IS NOT NULL AND (source = 'comment' OR comment_id IS NULL) OR item_id IS NULL AND comment_id IS NULL),
    DROP CONSTRAINT reminders_source_check,
    ADD CONSTRAINT reminders_source_check CHECK (source IN ('work_item', 'comment')),
    DROP COLUMN page_id;
ALTER TABLE notifications
    DROP CONSTRAINT notifications_source_check,
    ADD CONSTRAINT notifications_source_check CHECK (item_id IS NOT NULL OR reminder_id IS NOT NULL AND comment_id IS NULL AND activity_id IS NULL),
    DROP COLUMN page_id;
DROP TABLE page_subscriptions;
ALTER TABLE comment_conversions DROP CONSTRAINT comment_conversions_subject_check, DROP COLUMN page_id, ALTER COLUMN item_id SET NOT NULL;
ALTER TABLE comment_assignments DROP CONSTRAINT comment_assignments_subject_check, DROP COLUMN page_id, ALTER COLUMN item_id SET NOT NULL;
ALTER TABLE work_item_comments DROP CONSTRAINT work_item_comments_subject_check, DROP COLUMN page_id CASCADE, ALTER COLUMN item_id SET NOT NULL;
