package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/drzero42/nexorious/internal/discovery"
)

func TestDiscoveryRespectsUserOwnershipEngagementAndCompletion(t *testing.T) {
	truncateAllTables(t)
	e := newTestEcho(t, testDB, testCfg())
	uid, token := loginNewUser(t, e, "discovery", false)
	other, _ := loginNewUser(t, e, "discovery-other", false)
	ctx := context.Background()
	asOf := time.Now().UTC()

	seed := func(id, owner, title, genre string, hours *float64, playedAt *time.Time, known, retired, available bool, completion, ownership string, mastery *string, rating *int32, wishlisted bool, gameType *int16) {
		t.Helper()
		gameID := insertTestGameWithGenre(t, testDB, title, genre)
		if _, err := testDB.ExecContext(ctx, "UPDATE games SET igdb_game_type = ? WHERE id = ?", gameType, gameID); err != nil {
			t.Fatal(err)
		}
		insertTestUserGame(t, testDB, id, owner, int(gameID))
		if _, err := testDB.ExecContext(ctx,
			`UPDATE user_games SET retired = ?, completion_type = 'completable', completion_status = ?, mastery = ?, personal_rating = ?, is_wishlisted = ? WHERE id = ?`,
			retired, completion, mastery, rating, wishlisted, id,
		); err != nil {
			t.Fatal(err)
		}
		if _, err := testDB.ExecContext(ctx,
			`INSERT INTO user_game_platforms (id, user_game_id, platform, hours_played, last_played_at, playtime_known, is_available, ownership_status) VALUES (?, ?, 'pc-windows', ?, ?, ?, ?, ?)`,
			id+"-copy", id, hours, playedAt, known, available, ownership,
		); err != nil {
			t.Fatal(err)
		}
	}
	played := 42.0
	zero := 0.0
	activeAt := asOf.Add(-48 * time.Hour)
	parkedAt := asOf.Add(-200 * 24 * time.Hour)
	expert := "expert"
	five := int32(5)
	dlc := int16(1)

	seed("completed-active", uid, "Completed and Active", "Simulation", &played, &activeAt, true, false, true, "completed", "owned", nil, &five, false, nil)
	seed("expert-parked", uid, "Expert and Parked", "Puzzle", &played, &parkedAt, true, false, true, "incomplete", "owned", &expert, nil, false, nil)
	if _, err := testDB.ExecContext(ctx, `UPDATE user_games SET completion_type = 'open_ended' WHERE id = 'expert-parked'`); err != nil {
		t.Fatal(err)
	}
	seed("owned-unplayed", uid, "Owned, Unplayed", "Simulation", &zero, nil, true, false, true, "unknown", "owned", nil, nil, false, nil)
	seed("unknown-activity", uid, "Unknown Activity", "Simulation", nil, nil, false, false, true, "unknown", "owned", nil, nil, false, nil)
	seed("retired", uid, "Retired", "Simulation", &played, &activeAt, true, true, true, "completed", "owned", nil, &five, false, nil)
	seed("unavailable", uid, "Unavailable", "Simulation", &zero, nil, true, false, false, "unknown", "owned", nil, nil, false, nil)
	seed("not-owned", uid, "No Longer Owned", "Simulation", &zero, nil, true, false, true, "unknown", "no_longer_owned", nil, nil, false, nil)
	seed("wishlisted", uid, "Wishlisted", "Simulation", &zero, nil, true, false, true, "unknown", "owned", nil, nil, true, nil)
	seed("dlc", uid, "DLC", "Simulation", &zero, nil, true, false, true, "unknown", "owned", nil, nil, false, &dlc)
	seed("another-user", other, "Another User's Game", "Simulation", &zero, nil, true, false, true, "unknown", "owned", nil, nil, false, nil)

	rec := sessionRequest(t, e, http.MethodGet, "/api/user-games/discovery", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var out discovery.Groups
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Resume) != 1 || out.Resume[0].ID != "completed-active" || len(out.Rediscover) != 1 || out.Rediscover[0].ID != "expert-parked" || len(out.Unplayed) != 1 || out.Unplayed[0].ID != "owned-unplayed" {
		t.Fatalf("unexpected recommendation groups: %+v", out)
	}
	if got, want := out.Resume[0].Reasons, []discovery.Reason{{Code: "recent_activity"}, {Code: "rated_highly"}, {Code: "completed_goal"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("resume reasons = %v, want %v", got, want)
	}
	if got, want := out.Rediscover[0].Reasons, []discovery.Reason{{Code: "parked"}, {Code: "open_ended"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("rediscover reasons = %v, want %v", got, want)
	}
	if got, want := out.Unplayed[0].Reasons, []discovery.Reason{{Code: "unplayed"}, {Code: "preferred_genre", Genre: "Simulation"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("unplayed reasons = %v, want %v", got, want)
	}
}
