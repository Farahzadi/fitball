-- +goose Up
CREATE TABLE matches (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    draft_result_id uuid NOT NULL REFERENCES draft_results (id) ON DELETE CASCADE,
    seq bigint GENERATED ALWAYS AS IDENTITY,
    team_a_id uuid NOT NULL,
    team_a_score smallint NOT NULL CHECK (team_a_score BETWEEN 0 AND 99),
    team_b_id uuid NOT NULL,
    team_b_score smallint NOT NULL CHECK (team_b_score BETWEEN 0 AND 99),
    logged_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (team_a_id <> team_b_id),
    UNIQUE (id, draft_result_id),
    FOREIGN KEY (team_a_id, draft_result_id)
        REFERENCES teams (id, draft_result_id) ON DELETE CASCADE,
    FOREIGN KEY (team_b_id, draft_result_id)
        REFERENCES teams (id, draft_result_id) ON DELETE CASCADE
);

CREATE INDEX matches_draft_result_seq_idx ON matches (draft_result_id, seq);

CREATE TABLE match_goals (
    match_id uuid NOT NULL,
    draft_result_id uuid NOT NULL,
    side smallint NOT NULL CHECK (side IN (1, 2)),
    draft_player_id uuid NOT NULL,
    goals smallint NOT NULL CHECK (goals BETWEEN 1 AND 99),
    PRIMARY KEY (match_id, draft_player_id),
    FOREIGN KEY (match_id, draft_result_id)
        REFERENCES matches (id, draft_result_id) ON DELETE CASCADE,
    FOREIGN KEY (draft_player_id, draft_result_id)
        REFERENCES draft_players (id, draft_result_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS match_goals;
DROP TABLE IF EXISTS matches;
