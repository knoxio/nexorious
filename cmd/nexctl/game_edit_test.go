package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGameEditStatusAndTags(t *testing.T) {
	const id = "123e4567-e89b-12d3-a456-426614174000"
	var gotStatus string
	var gotTags []any
	mux := http.NewServeMux()
	mux.HandleFunc("/api/user-games/"+id, func(w http.ResponseWriter, r *http.Request) {
		// GET for current tags (tag merge) and for ref resolution.
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": id, "game": map[string]any{"title": "X"},
			"tags": []map[string]any{{"id": "t1", "name": "RPG"}},
		})
	})
	mux.HandleFunc("/api/user-games/"+id+"/progress", func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		gotStatus, _ = b["play_status"].(string)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": id})
	})
	mux.HandleFunc("/api/user-games/"+id+"/tags", func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		gotTags = b["tags"].([]any)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": id})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	out, err := runNexctl(t, srv.URL, "", "game", "edit", id, "--status", "completed", "--tag", "Favourite", "--untag", "RPG")
	if err != nil {
		t.Fatalf("edit: %v\n%s", err, out)
	}
	if gotStatus != "completed" {
		t.Fatalf("status = %q", gotStatus)
	}
	// current {RPG} + add {Favourite} - remove {RPG} = {Favourite}
	if len(gotTags) != 1 || gotTags[0] != "Favourite" {
		t.Fatalf("tags = %v", gotTags)
	}
}

// TestGameEditFilterSingleConfirms verifies a --filter edit matching exactly one
// game still requires confirmation (a filtered edit is bulk regardless of count).
// With no -y and empty stdin the confirm is declined, so the edit aborts before
// any mutating call.
func TestGameEditFilterSingleConfirms(t *testing.T) {
	var mutated bool
	mux := http.NewServeMux()
	mux.HandleFunc("/api/user-games", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"user_games": []map[string]any{{"id": "ug-1", "game": map[string]any{"title": "Solo"}}},
			"total":      1,
		})
	})
	mux.HandleFunc("/api/user-games/ug-1/progress", func(w http.ResponseWriter, _ *http.Request) {
		mutated = true
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "ug-1"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	// non-TTY, declines confirm
	_, err := runNexctl(t, srv.URL, "", "game", "edit", "--filter", "--filter-status", "completed", "--status", "in_progress")
	if err == nil {
		t.Fatal("expected --filter edit to require confirmation and abort")
	}
	if mutated {
		t.Fatal("edit applied a mutation despite declined confirmation")
	}
}

func TestGameEditIndependentStatus(t *testing.T) {
	const id = "123e4567-e89b-12d3-a456-426614174000"
	mux := http.NewServeMux()
	var updated bool
	mux.HandleFunc("/api/user-games/"+id, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body["completion_type"] != "open_ended" || body["completion_status"] != "incomplete" || body["retired"] != false {
				t.Errorf("update = %v", body)
			}
			if value, found := body["mastery"]; !found || value != nil {
				t.Errorf("expected explicit mastery clear, got %v", body)
			}
			if _, found := body["play_status"]; found {
				t.Errorf("legacy status unexpectedly edited")
			}
			updated = true
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"id": id, "game": map[string]any{"title": "Factory"}}); err != nil {
			t.Error(err)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	if out, err := runNexctl(t, srv.URL, "", "game", "edit", id, "--completion-type", "open_ended", "--completion-status", "incomplete", "--mastery=", "--retired=false"); err != nil {
		t.Fatalf("edit: %v\n%s", err, out)
	}
	if !updated {
		t.Fatal("expected independent status update")
	}
}
