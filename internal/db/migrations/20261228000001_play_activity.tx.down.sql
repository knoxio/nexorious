DROP FUNCTION game_engagement(text, timestamp with time zone, boolean, boolean);
DROP FUNCTION engagement_for_date(timestamp with time zone, timestamp with time zone);
DROP FUNCTION game_last_played(text, timestamp with time zone);

ALTER TABLE external_game_platforms
    DROP COLUMN last_played_at,
    DROP COLUMN activity_after,
    DROP COLUMN activity_before,
    DROP COLUMN playtime_known;

ALTER TABLE user_game_platforms
    DROP COLUMN last_played_at,
    DROP COLUMN activity_after,
    DROP COLUMN activity_before,
    DROP COLUMN playtime_known;
