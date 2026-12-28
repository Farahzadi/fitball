-- +goose Up
CREATE TABLE weekly_attendance (
    player_id uuid PRIMARY KEY REFERENCES players (id) ON DELETE CASCADE,
    marked_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX weekly_attendance_marked_at_idx
    ON weekly_attendance (marked_at ASC, player_id ASC);

-- +goose Down
DROP TABLE IF EXISTS weekly_attendance;
