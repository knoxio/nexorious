package api

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/activity"
	"github.com/drzero42/nexorious/internal/auth"
	"github.com/drzero42/nexorious/internal/discovery"
	"github.com/drzero42/nexorious/internal/enum"
)

const discoveryLimit = 6

// HandleDiscovery returns recommendations grouped by resume, rediscover and
// unplayed-owned intents. It reads only from the caller's accessible library.
func (h *UserGamesHandler) HandleDiscovery(c *echo.Context) error {
	ctx := c.Request().Context()
	userID := auth.UserIDFromContext(c)
	asOf := time.Now().UTC()
	var candidates []discovery.Candidate
	err := h.db.NewSelect().
		TableExpr("user_games AS ug").
		ColumnExpr("ug.id, g.title, g.cover_art_url, g.genre, ug.personal_rating, ug.is_loved, ug.completion_type, ug.completion_status, ug.mastery, ug.retired").
		ColumnExpr(activity.EngagementSQL+" AS engagement", asOf).
		ColumnExpr(activity.LastPlayedSQL+" AS last_played", asOf).
		Join("JOIN games AS g ON g.id = ug.game_id").
		Where("ug.user_id = ? AND NOT ug.is_wishlisted", userID).
		Where("(g.igdb_game_type IS NULL OR g.igdb_game_type NOT IN (?))", bun.List(enum.DLCGameTypes)).
		Where("EXISTS (SELECT 1 FROM user_game_platforms AS copy WHERE copy.user_game_id = ug.id AND copy.is_available AND copy.ownership_status IS DISTINCT FROM ?)", enum.OwnershipNoLongerOwned).
		Scan(ctx, &candidates)
	if err != nil {
		return dbError(ctx, "discovery: load candidates", err)
	}
	return c.JSON(http.StatusOK, discovery.Rank(candidates, discoveryLimit))
}
