ALTER TABLE user_game_platforms
    ADD COLUMN last_played_at timestamp with time zone,
    ADD COLUMN activity_after timestamp with time zone,
    ADD COLUMN activity_before timestamp with time zone,
    ADD COLUMN playtime_known boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT user_game_platforms_activity_bounds CHECK (
        (activity_after IS NULL AND activity_before IS NULL) OR
        (activity_after IS NOT NULL AND activity_before IS NOT NULL AND activity_after <= activity_before)
    );

ALTER TABLE external_game_platforms
    ADD COLUMN last_played_at timestamp with time zone,
    ADD COLUMN activity_after timestamp with time zone,
    ADD COLUMN activity_before timestamp with time zone,
    ADD COLUMN playtime_known boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT external_game_platforms_activity_bounds CHECK (
        (activity_after IS NULL AND activity_before IS NULL) OR
        (activity_after IS NOT NULL AND activity_before IS NOT NULL AND activity_after <= activity_before)
    );

UPDATE user_game_platforms SET playtime_known = true WHERE hours_played > 0;
UPDATE external_game_platforms SET playtime_known = true WHERE hours_played > 0;

CREATE FUNCTION game_last_played(game_id text, as_of timestamp with time zone)
RETURNS timestamp with time zone
LANGUAGE SQL STABLE AS $$
    SELECT max(last_played_at)
    FROM user_game_platforms
    WHERE user_game_id = game_id
      AND last_played_at > '1970-01-01 UTC'
      AND last_played_at <= as_of
$$;

CREATE FUNCTION engagement_for_date(played_at timestamp with time zone, as_of timestamp with time zone)
RETURNS text
LANGUAGE SQL IMMUTABLE STRICT AS $$
    SELECT CASE
        WHEN as_of - played_at < interval '336 hours' THEN 'playing'
        WHEN as_of - played_at < interval '720 hours' THEN 'active'
        WHEN as_of - played_at < interval '4320 hours' THEN 'recently_played'
        ELSE 'parked'
    END
$$;

CREATE FUNCTION game_engagement(game_id text, as_of timestamp with time zone, historical_played boolean, retired boolean)
RETURNS text
LANGUAGE SQL STABLE AS $$
    WITH evidence AS (
        SELECT
            max(last_played_at) FILTER (WHERE last_played_at > '1970-01-01 UTC' AND last_played_at <= as_of) AS exact_date,
            max(activity_after) FILTER (WHERE activity_after > '1970-01-01 UTC' AND activity_before <= as_of) AS observed_after,
            max(activity_before) FILTER (WHERE activity_after > '1970-01-01 UTC' AND activity_before <= as_of) AS observed_before,
            bool_or(hours_played > 0) AS played,
            bool_and(playtime_known AND hours_played IS NOT NULL AND hours_played = 0) AS unplayed
        FROM user_game_platforms
        WHERE user_game_id = game_id
    ), activity_bounds AS (
        SELECT
            greatest(exact_date, observed_after) AS lower_bound,
            greatest(exact_date, observed_before) AS upper_bound,
            played, unplayed
        FROM evidence
    )
    SELECT CASE
        WHEN retired THEN 'retired'
        WHEN lower_bound IS NOT NULL AND engagement_for_date(lower_bound, as_of) = engagement_for_date(upper_bound, as_of)
            THEN engagement_for_date(lower_bound, as_of)
        WHEN lower_bound IS NOT NULL OR historical_played OR played THEN 'played_previously'
        WHEN unplayed THEN 'unplayed'
        ELSE 'unknown'
    END
    FROM activity_bounds
$$;
