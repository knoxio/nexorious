WITH schema_state AS (
    SELECT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = 'user_games'::regclass
            AND attname = 'legacy_play_status'
            AND NOT attisdropped
    ) AS migrated
), source AS (
    SELECT schema_state.migrated, to_jsonb(ug) AS game
    FROM user_games AS ug
    CROSS JOIN schema_state
), status AS (
    SELECT migrated,
        CASE WHEN migrated THEN game->>'legacy_play_status' ELSE game->>'play_status' END AS legacy_status,
        CASE WHEN migrated THEN game->>'completion_status'
            WHEN game->>'play_status' IN ('completed', 'mastered', 'dominated') THEN 'completed'
            ELSE 'unknown'
        END AS completion_status,
        CASE WHEN migrated THEN game->>'completion_type' ELSE 'unclassified' END AS completion_type,
        CASE WHEN migrated THEN game->>'mastery'
            WHEN game->>'play_status' IN ('mastered', 'dominated') THEN 'expert'
        END AS mastery,
        CASE WHEN migrated THEN (game->>'retired')::boolean
            ELSE COALESCE(game->>'play_status' IN ('dropped', 'not_interested'), false)
        END AS retired,
        game->>'completed_at' AS completed_at,
        game->>'retired_at' AS retired_at
    FROM source
)
SELECT CASE WHEN migrated THEN 'observed' ELSE 'expected' END AS phase,
    COALESCE(legacy_status, '(none)') AS legacy_status,
    count(*) AS games,
    count(*) FILTER (WHERE completion_status = 'completed') AS completed,
    count(*) FILTER (WHERE completion_status = 'completed' AND completed_at IS NULL) AS completed_without_date,
    count(*) FILTER (WHERE mastery = 'expert') AS expert,
    count(*) FILTER (WHERE retired) AS retired,
    count(*) FILTER (WHERE retired AND retired_at IS NULL) AS retired_without_date,
    count(*) FILTER (WHERE completion_type = 'unclassified') AS unclassified,
    count(*) FILTER (WHERE legacy_status IN ('in_progress', 'replay', 'shelved')) AS review_legacy
FROM status
GROUP BY migrated, legacy_status
ORDER BY legacy_status NULLS LAST;
