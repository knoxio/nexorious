package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestIndependentStatusAPI(t *testing.T) {
	truncateAllTables(t)
	e := newTestEcho(t, testDB, testCfg())
	user, token := loginNewUser(t, e, "independent-status", false)
	gameID := insertTestGame(t, testDB, "Independent Status")
	insertTestUserGame(t, testDB, "ug-independent-status", user, int(gameID))

	path := "/api/user-games/ug-independent-status"
	put := func(payload map[string]any, want int) map[string]any {
		t.Helper()
		rec := sessionRequest(t, e, http.MethodPut, path, token, payload)
		if rec.Code != want {
			t.Fatalf("PUT %v: want %d, got %d: %s", payload, want, rec.Code, rec.Body.String())
		}
		var result map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return result
	}
	changed := put(map[string]any{
		"completion_status": "completed", "completion_type": "open_ended", "mastery": "expert",
		"completed_at": "2024-03-12T10:00:00Z",
	}, http.StatusOK)
	if changed["mastery"] != "expert" || changed["completion_status"] != "completed" || changed["completion_type"] != "open_ended" || changed["completed_at"] == nil || changed["retired"] != false {
		t.Fatalf("independent response: %+v", changed)
	}
	changed = put(map[string]any{"retired": true}, http.StatusOK)
	if changed["retired"] != true || changed["retired_at"] == nil || changed["mastery"] != "expert" {
		t.Fatalf("retirement response: %+v", changed)
	}
	put(map[string]any{"legacy_play_status": "replay"}, http.StatusBadRequest)
	put(map[string]any{"retired": "true"}, http.StatusBadRequest)
	put(map[string]any{"completion_type": nil}, http.StatusBadRequest)
	put(map[string]any{"mastery": "mastered"}, http.StatusBadRequest)
	put(map[string]any{"completion_status": "incomplete", "completed_at": "2024-03-12T10:00:00Z"}, http.StatusBadRequest)
	changed = put(map[string]any{"retired": false, "mastery": nil}, http.StatusOK)
	if changed["retired"] != false || changed["retired_at"] != nil || changed["mastery"] != nil || changed["completion_status"] != "completed" {
		t.Fatalf("restoration or mastery clear: %+v", changed)
	}
	changed = put(map[string]any{"completion_status": "incomplete"}, http.StatusOK)
	if changed["completion_status"] != "incomplete" || changed["completed_at"] != nil {
		t.Fatalf("date not cleared with completion correction: %+v", changed)
	}
}
