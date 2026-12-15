-- +goose Up
ALTER TABLE players
    DROP CONSTRAINT players_strength_check,
    ADD CONSTRAINT players_strength_check CHECK (strength BETWEEN 1 AND 10),
    DROP CONSTRAINT players_speed_check,
    ADD CONSTRAINT players_speed_check CHECK (speed BETWEEN 1 AND 10),
    DROP CONSTRAINT players_stamina_check,
    ADD CONSTRAINT players_stamina_check CHECK (stamina BETWEEN 1 AND 10),
    DROP CONSTRAINT players_dribble_check,
    ADD CONSTRAINT players_dribble_check CHECK (dribble BETWEEN 1 AND 10),
    DROP CONSTRAINT players_shooting_check,
    ADD CONSTRAINT players_shooting_check CHECK (shooting BETWEEN 1 AND 10),
    DROP CONSTRAINT players_passing_check,
    ADD CONSTRAINT players_passing_check CHECK (passing BETWEEN 1 AND 10),
    DROP CONSTRAINT players_intelligence_check,
    ADD CONSTRAINT players_intelligence_check CHECK (intelligence BETWEEN 1 AND 10),
    DROP CONSTRAINT players_defence_check,
    ADD CONSTRAINT players_defence_check CHECK (defence BETWEEN 1 AND 10),
    DROP CONSTRAINT players_goalkeeper_check,
    ADD CONSTRAINT players_goalkeeper_check CHECK (goalkeeper BETWEEN 1 AND 10);

ALTER TABLE draft_players
    DROP CONSTRAINT draft_players_strength_check,
    ADD CONSTRAINT draft_players_strength_check CHECK (strength BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_speed_check,
    ADD CONSTRAINT draft_players_speed_check CHECK (speed BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_stamina_check,
    ADD CONSTRAINT draft_players_stamina_check CHECK (stamina BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_dribble_check,
    ADD CONSTRAINT draft_players_dribble_check CHECK (dribble BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_shooting_check,
    ADD CONSTRAINT draft_players_shooting_check CHECK (shooting BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_passing_check,
    ADD CONSTRAINT draft_players_passing_check CHECK (passing BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_intelligence_check,
    ADD CONSTRAINT draft_players_intelligence_check CHECK (intelligence BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_defence_check,
    ADD CONSTRAINT draft_players_defence_check CHECK (defence BETWEEN 1 AND 10),
    DROP CONSTRAINT draft_players_goalkeeper_check,
    ADD CONSTRAINT draft_players_goalkeeper_check CHECK (goalkeeper BETWEEN 1 AND 10);

DROP INDEX draft_players_result_overall_player_idx;

ALTER TABLE players DROP COLUMN overall;
ALTER TABLE players ADD COLUMN overall numeric(3,1) GENERATED ALWAYS AS (
    ROUND((strength * 1 + speed * 3 + stamina * 2 + dribble * 3
        + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
        + goalkeeper * 2)::numeric / 24.0, 1)
) STORED;

ALTER TABLE draft_players DROP COLUMN overall;
ALTER TABLE draft_players
    ADD COLUMN overall numeric(3,1) GENERATED ALWAYS AS (
        ROUND((strength * 1 + speed * 3 + stamina * 2 + dribble * 3
            + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
            + goalkeeper * 2)::numeric / 24.0, 1)
    ) STORED NOT NULL,
    ADD CONSTRAINT draft_players_overall_check CHECK (
        overall BETWEEN 1.0 AND 10.0
        AND overall = ROUND((strength * 1 + speed * 3 + stamina * 2 + dribble * 3
            + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
            + goalkeeper * 2)::numeric / 24.0, 1)
    );

CREATE INDEX draft_players_result_overall_player_idx
    ON draft_players (draft_result_id, overall DESC, player_id ASC);

-- +goose Down
DROP INDEX draft_players_result_overall_player_idx;

ALTER TABLE players DROP COLUMN overall;
ALTER TABLE players ADD COLUMN overall smallint GENERATED ALWAYS AS (
    strength * 1 + speed * 3 + stamina * 2 + dribble * 3
    + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
    + goalkeeper * 2
) STORED;

ALTER TABLE draft_players DROP COLUMN overall;
ALTER TABLE draft_players ADD COLUMN overall smallint NOT NULL CHECK (
    overall BETWEEN 24 AND 2400
    AND overall = strength * 1 + speed * 3 + stamina * 2 + dribble * 3
        + shooting * 3 + passing * 3 + intelligence * 3 + defence * 4
        + goalkeeper * 2
);

CREATE INDEX draft_players_result_overall_player_idx
    ON draft_players (draft_result_id, overall DESC, player_id ASC);

ALTER TABLE players
    DROP CONSTRAINT players_strength_check,
    ADD CONSTRAINT players_strength_check CHECK (strength BETWEEN 1 AND 100),
    DROP CONSTRAINT players_speed_check,
    ADD CONSTRAINT players_speed_check CHECK (speed BETWEEN 1 AND 100),
    DROP CONSTRAINT players_stamina_check,
    ADD CONSTRAINT players_stamina_check CHECK (stamina BETWEEN 1 AND 100),
    DROP CONSTRAINT players_dribble_check,
    ADD CONSTRAINT players_dribble_check CHECK (dribble BETWEEN 1 AND 100),
    DROP CONSTRAINT players_shooting_check,
    ADD CONSTRAINT players_shooting_check CHECK (shooting BETWEEN 1 AND 100),
    DROP CONSTRAINT players_passing_check,
    ADD CONSTRAINT players_passing_check CHECK (passing BETWEEN 1 AND 100),
    DROP CONSTRAINT players_intelligence_check,
    ADD CONSTRAINT players_intelligence_check CHECK (intelligence BETWEEN 1 AND 100),
    DROP CONSTRAINT players_defence_check,
    ADD CONSTRAINT players_defence_check CHECK (defence BETWEEN 1 AND 100),
    DROP CONSTRAINT players_goalkeeper_check,
    ADD CONSTRAINT players_goalkeeper_check CHECK (goalkeeper BETWEEN 1 AND 100);

ALTER TABLE draft_players
    DROP CONSTRAINT draft_players_strength_check,
    ADD CONSTRAINT draft_players_strength_check CHECK (strength BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_speed_check,
    ADD CONSTRAINT draft_players_speed_check CHECK (speed BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_stamina_check,
    ADD CONSTRAINT draft_players_stamina_check CHECK (stamina BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_dribble_check,
    ADD CONSTRAINT draft_players_dribble_check CHECK (dribble BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_shooting_check,
    ADD CONSTRAINT draft_players_shooting_check CHECK (shooting BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_passing_check,
    ADD CONSTRAINT draft_players_passing_check CHECK (passing BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_intelligence_check,
    ADD CONSTRAINT draft_players_intelligence_check CHECK (intelligence BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_defence_check,
    ADD CONSTRAINT draft_players_defence_check CHECK (defence BETWEEN 1 AND 100),
    DROP CONSTRAINT draft_players_goalkeeper_check,
    ADD CONSTRAINT draft_players_goalkeeper_check CHECK (goalkeeper BETWEEN 1 AND 100);
