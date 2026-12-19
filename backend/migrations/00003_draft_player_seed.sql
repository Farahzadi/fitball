-- +goose Up
-- Seed each drafted player came from: 1..q for complete seeds, 0 for the
-- final partial (remainder) seed. NULL for drafts saved before seeds were
-- stored; clients derive labels for those.
ALTER TABLE draft_players
    ADD COLUMN seed smallint NULL,
    ADD CONSTRAINT draft_players_seed_check CHECK (seed IS NULL OR seed >= 0);

-- +goose Down
ALTER TABLE draft_players DROP COLUMN seed;
