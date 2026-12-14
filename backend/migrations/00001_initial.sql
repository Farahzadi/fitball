-- +goose Up
CREATE TABLE players (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (btrim(name) <> ''),
    strength smallint NOT NULL CHECK (strength BETWEEN 1 AND 100),
    speed smallint NOT NULL CHECK (speed BETWEEN 1 AND 100),
    stamina smallint NOT NULL CHECK (stamina BETWEEN 1 AND 100),
    dribble smallint NOT NULL CHECK (dribble BETWEEN 1 AND 100),
    shooting smallint NOT NULL CHECK (shooting BETWEEN 1 AND 100),
    passing smallint NOT NULL CHECK (passing BETWEEN 1 AND 100),
    intelligence smallint NOT NULL CHECK (intelligence BETWEEN 1 AND 100),
    defence smallint NOT NULL CHECK (defence BETWEEN 1 AND 100),
    goalkeeper smallint NOT NULL CHECK (goalkeeper BETWEEN 1 AND 100),
    overall smallint GENERATED ALWAYS AS (
        strength * 1 + speed * 3 + stamina * 2 + dribble * 3
        + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
        + goalkeeper * 2
    ) STORED
);

CREATE TABLE app_settings (
    id smallint PRIMARY KEY CHECK (id = 1),
    default_team_count integer NOT NULL DEFAULT 3 CHECK (default_team_count >= 2)
);

INSERT INTO app_settings (id, default_team_count) VALUES (1, 3);

CREATE TABLE draft_results (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT now(),
    team_count integer NOT NULL CHECK (team_count >= 2)
);

CREATE INDEX draft_results_created_at_id_idx
    ON draft_results (created_at DESC, id DESC);

CREATE TABLE draft_players (
    id uuid PRIMARY KEY,
    draft_result_id uuid NOT NULL REFERENCES draft_results (id) ON DELETE CASCADE,
    player_id uuid NOT NULL,
    name text NOT NULL,
    strength smallint NOT NULL CHECK (strength BETWEEN 1 AND 100),
    speed smallint NOT NULL CHECK (speed BETWEEN 1 AND 100),
    stamina smallint NOT NULL CHECK (stamina BETWEEN 1 AND 100),
    dribble smallint NOT NULL CHECK (dribble BETWEEN 1 AND 100),
    shooting smallint NOT NULL CHECK (shooting BETWEEN 1 AND 100),
    passing smallint NOT NULL CHECK (passing BETWEEN 1 AND 100),
    intelligence smallint NOT NULL CHECK (intelligence BETWEEN 1 AND 100),
    defence smallint NOT NULL CHECK (defence BETWEEN 1 AND 100),
    goalkeeper smallint NOT NULL CHECK (goalkeeper BETWEEN 1 AND 100),
    overall smallint NOT NULL CHECK (
        overall BETWEEN 24 AND 2400
        AND overall = strength * 1 + speed * 3 + stamina * 2 + dribble * 3
            + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
            + goalkeeper * 2
    ),
    UNIQUE (draft_result_id, player_id),
    UNIQUE (id, draft_result_id)
);

CREATE INDEX draft_players_result_overall_player_idx
    ON draft_players (draft_result_id, overall DESC, player_id ASC);

CREATE TABLE teams (
    id uuid PRIMARY KEY,
    draft_result_id uuid NOT NULL REFERENCES draft_results (id) ON DELETE CASCADE,
    number smallint NOT NULL CHECK (number >= 1),
    UNIQUE (draft_result_id, number),
    UNIQUE (id, draft_result_id)
);

CREATE TABLE team_players (
    draft_result_id uuid NOT NULL,
    team_id uuid NOT NULL,
    draft_player_id uuid NOT NULL,
    PRIMARY KEY (team_id, draft_player_id),
    UNIQUE (draft_player_id),
    FOREIGN KEY (team_id, draft_result_id)
        REFERENCES teams (id, draft_result_id) ON DELETE CASCADE,
    FOREIGN KEY (draft_player_id, draft_result_id)
        REFERENCES draft_players (id, draft_result_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS team_players;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS draft_players;
DROP TABLE IF EXISTS draft_results;
DROP TABLE IF EXISTS app_settings;
DROP TABLE IF EXISTS players;
