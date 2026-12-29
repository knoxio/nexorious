package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/drzero42/nexorious/internal/api"
)

func TestIndependentGameStatusListAndStats(t *testing.T) {
	truncateAllTables(t)
	e := newTestEcho(t, testDB, testCfg())
	_, token := loginNewUser(t, e, "engagement-stats", false)
	now := time.Now().UTC()
	type fixture struct {
		title     string
		playedAt  *time.Time
		hours     float64
		completed bool
		retired   bool
	}
	active := now.Add(-48 * time.Hour)
	parked := now.Add(-200 * 24 * time.Hour)
	fixtures := []fixture{
		{"Completed Replay", &active, 30, true, false},
		{"Parked Game", &parked, 20, false, false},
		{"Historical Only", nil, 5, false, false},
		{"Retired Game", &active, 7, false, true},
	}
	ids := map[string]string{}
	for _, f := range fixtures {
		g := insertTestGame(t, testDB, f.title)
		copy := map[string]any{"platform": "pc-windows", "hours_played": f.hours}
		if f.playedAt != nil {
			copy["last_played_at"] = f.playedAt.Format(time.RFC3339)
		}
		body := map[string]any{"game_id": g, "platforms": []map[string]any{copy}}
		rec := sessionRequest(t, e, http.MethodPost, "/api/user-games", token, body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: %d %s", f.title, rec.Code, rec.Body.String())
		}
		var entry struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &entry); err != nil {
			t.Fatal(err)
		}
		ids[f.title] = entry.ID
		if f.completed || f.retired {
			update := map[string]any{}
			if f.completed {
				update["completion_type"] = "completable"
				update["completion_status"] = "completed"
				update["mastery"] = "expert"
			}
			if f.retired {
				update["retired"] = true
			}
			rec := sessionRequest(t, e, http.MethodPut, "/api/user-games/"+entry.ID, token, update)
			if rec.Code != http.StatusOK {
				t.Fatalf("update %s: %d %s", f.title, rec.Code, rec.Body.String())
			}
		}
	}
	for _, path := range []string{"/api/user-games", "/api/user-games/ids"} {
		for _, query := range []string{"engagement=playingg", "completion_type=invalid", "completion_status=completed&completion_status=invalid", "mastery=expert&mastery=invalid"} {
			response := sessionRequest(t, e, http.MethodGet, path+"?"+query, token, nil)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected invalid filter to be rejected: %s %d %s", query, response.Code, response.Body.String())
			}
		}
	}
	query := "/api/user-games?engagement=playing&engagement=active&completion_status=completed&mastery=expert"
	rec := sessionRequest(t, e, http.MethodGet, query, token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	var list api.UserGameListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if list.Total != 1 || len(list.UserGames) != 1 || list.UserGames[0].ID != ids["Completed Replay"] || string(list.UserGames[0].Engagement) != "playing" {
		t.Fatalf("expected one explicitly completed active game, got %+v", list)
	}
	rec = sessionRequest(t, e, http.MethodGet, "/api/user-games/ids?engagement=parked&engagement=played_previously", token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("ids: %d %s", rec.Code, rec.Body.String())
	}
	var matched api.UserGameIDsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &matched); err != nil {
		t.Fatal(err)
	}
	if len(matched.IDs) != 2 {
		t.Fatalf("expected parked and undated games, got %v", matched.IDs)
	}
	rec = sessionRequest(t, e, http.MethodGet, "/api/user-games/stats", token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats: %d %s", rec.Code, rec.Body.String())
	}
	var stats api.CollectionStatsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"playing", "parked", "played_previously", "retired"} {
		if stats.EngagementStats[status] != 1 {
			t.Fatalf("expected one %s, got %v", status, stats.EngagementStats)
		}
	}
	if stats.CompletionOutcomeStats["completed"] != 1 {
		t.Fatalf("completion count = %v", stats.CompletionOutcomeStats)
	}
}
