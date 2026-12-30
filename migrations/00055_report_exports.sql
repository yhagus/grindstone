-- +goose Up
ALTER TABLE file_exports DROP CONSTRAINT file_exports_kind_check;
ALTER TABLE file_exports ADD CONSTRAINT file_exports_kind_check CHECK (
    (kind = 'work-items' AND workspace_id IS NOT NULL AND format IN ('csv', 'xlsx', 'json'))
    OR (kind = 'reports' AND workspace_id IS NOT NULL AND format IN ('csv', 'xlsx', 'pdf'))
    OR (kind = 'audit' AND workspace_id IS NULL AND format IN ('csv', 'json'))
);

-- A schedule holds a source reference, never the creator's query or results.
-- next_at is NULL while paused. Advancing it and enqueueing share one transaction.
CREATE TABLE report_schedules (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    report_id uuid,
    dashboard_id uuid,
    widget_id uuid,
    format text NOT NULL CHECK (format IN ('csv', 'xlsx', 'pdf')),
    frequency text NOT NULL CHECK (frequency IN ('daily','weekly')),
    weekday text CHECK (weekday IN ('monday','tuesday','wednesday','thursday','friday','saturday','sunday')),
    time_of_day text NOT NULL CHECK (time_of_day ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    time_zone text NOT NULL,
    next_at timestamptz,
    CHECK ((frequency = 'weekly') = (weekday IS NOT NULL)),
    CHECK ((report_id IS NOT NULL AND dashboard_id IS NULL AND widget_id IS NULL)
        OR (report_id IS NULL AND dashboard_id IS NOT NULL AND widget_id IS NOT NULL)),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, report_id) REFERENCES saved_reports (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, dashboard_id) REFERENCES reporting_dashboards (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX report_schedules_owner ON report_schedules (workspace_id, user_id, id);
CREATE INDEX report_schedules_due ON report_schedules (next_at, id) WHERE next_at IS NOT NULL;

-- +goose Down
DROP TABLE report_schedules;
DELETE FROM file_exports WHERE kind = 'reports';
ALTER TABLE file_exports DROP CONSTRAINT file_exports_kind_check;
ALTER TABLE file_exports ADD CONSTRAINT file_exports_kind_check CHECK (
    (kind = 'work-items' AND workspace_id IS NOT NULL AND format IN ('csv', 'xlsx', 'json'))
    OR (kind = 'audit' AND workspace_id IS NULL AND format IN ('csv', 'json'))
);
