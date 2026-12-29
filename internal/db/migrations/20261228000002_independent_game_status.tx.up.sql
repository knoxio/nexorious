ALTER TABLE user_games
    ADD COLUMN completion_type text NOT NULL DEFAULT 'unclassified'
        CHECK (completion_type IN ('unclassified', 'completable', 'open_ended')),
    ADD COLUMN completion_status text NOT NULL DEFAULT 'unknown'
        CHECK (completion_status IN ('unknown', 'incomplete', 'completed')),
    ADD COLUMN completed_at timestamptz,
    ADD COLUMN mastery text CHECK (mastery IN ('unfamiliar', 'familiar', 'proficient', 'expert')),
    ADD COLUMN retired boolean NOT NULL DEFAULT false,
    ADD COLUMN retired_at timestamptz,
    ADD COLUMN legacy_play_status text CHECK (legacy_play_status IN ('not_started', 'in_progress', 'completed', 'mastered', 'dominated', 'shelved', 'dropped', 'not_interested', 'replay')),
    ADD CONSTRAINT user_games_completion_date_check CHECK (completion_status = 'completed' OR completed_at IS NULL),
    ADD CONSTRAINT user_games_retirement_date_check CHECK (retired OR retired_at IS NULL);

UPDATE user_games SET
    legacy_play_status = play_status,
    completion_status = CASE WHEN play_status IN ('completed', 'mastered', 'dominated') THEN 'completed' ELSE 'unknown' END,
    mastery = CASE WHEN play_status IN ('mastered', 'dominated') THEN 'expert' ELSE NULL END,
    retired = COALESCE(play_status IN ('dropped', 'not_interested'), false);
