package librarysmells

import (
	"context"
	"testing"
)

// seedDLC links gameID to parentID as IGDB game type gameType, and sets the
// completion type, completion status, retirement and wishlist state.
func seedDLC(t *testing.T, ugID string, gameID, parentID int32, gameType int16, completionType, completionStatus string, retired, wishlisted bool) {
	t.Helper()
	ctx := context.Background()
	if _, err := testDB.NewRaw(`UPDATE games SET igdb_game_type = ?, igdb_parent_game_id = ? WHERE id = ?`,
		gameType, parentID, gameID).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	setEntry(t, ugID, completionType, completionStatus, retired, wishlisted)
}

// setEntry sets a user game’s completion, retirement and wishlist state.
func setEntry(t *testing.T, ugID, completionType, completionStatus string, retired, wishlisted bool) {
	t.Helper()
	if _, err := testDB.NewRaw(`UPDATE user_games SET completion_type = ?, completion_status = ?, retired = ?, is_wishlisted = ? WHERE id = ?`,
		completionType, completionStatus, retired, wishlisted, ugID).Exec(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestDetectUnfinishedDLC_StatusRules(t *testing.T) {
	cases := []struct {
		name                          string
		parent                        string
		parentRetired                 bool
		dlcType                       int16
		dlcCompletion                 string
		dlcGoal                       string
		dlcRetired, wishlisted, flags bool
	}{
		{"completed game, incomplete DLC", "completed", false, 1, "incomplete", "completable", false, false, true},
		{"completed game, unclassified expansion", "completed", false, 2, "unknown", "unclassified", false, false, true},
		{"completed game, unfinished episode", "completed", false, 6, "unknown", "completable", false, false, false},
		{"completed game, completed DLC", "completed", false, 1, "completed", "completable", false, false, false},
		{"completed game, retired DLC", "completed", false, 1, "unknown", "completable", true, false, false},
		{"completed game, open-ended DLC", "completed", false, 1, "unknown", "open_ended", false, false, false},
		{"completed game, wishlisted DLC", "completed", false, 1, "unknown", "completable", false, true, false},
		{"completed game, unfinished pack", "completed", false, 13, "unknown", "completable", false, false, false},
		{"completed game, unfinished port", "completed", false, 11, "incomplete", "completable", false, false, false},
		{"incomplete game, unfinished DLC", "incomplete", false, 1, "unknown", "completable", false, false, false},
		{"retired game, unfinished DLC", "completed", true, 1, "unknown", "completable", false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			truncateAllTables(t)
			userID := seedUser(t)
			game := seedUserGame(t, userID, 100)
			setCompletion(t, game, "completable", tc.parent, tc.parentRetired)
			dlc := seedUserGame(t, userID, 101)
			seedDLC(t, dlc, 101, 100, tc.dlcType, tc.dlcGoal, tc.dlcCompletion, tc.dlcRetired, tc.wishlisted)

			items, err := detectUnfinishedDLC(context.Background(), testDB, userID)
			if err != nil {
				t.Fatalf("detect: %v", err)
			}
			if got := flaggedIDSet(items)[game]; got != tc.flags {
				t.Errorf("flagged = %v, want %v", got, tc.flags)
			}
			if flaggedIDSet(items)[dlc] {
				t.Error("the DLC itself must not flag")
			}
		})
	}
}

// The finding is the game, once, naming each unfinished DLC; DLC not in the
// library and other users' DLC are not counted; an ignore suppresses it.
func TestDetectUnfinishedDLC_NamesEachUnfinishedDLC(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)
	game := seedUserGame(t, userID, 100)
	setCompletion(t, game, "completable", "completed", false)
	b := seedUserGame(t, userID, 102)
	seedDLC(t, b, 102, 100, 1, "completable", "incomplete", false, false)
	a := seedUserGame(t, userID, 101)
	seedDLC(t, a, 101, 100, 2, "unclassified", "unknown", false, false)
	done := seedUserGame(t, userID, 103)
	seedDLC(t, done, 103, 100, 1, "completable", "completed", false, false)
	// Another user's unfinished DLC of the same game is not this user's.
	other := seedUser(t)
	otherDLC := seedUserGame(t, other, 104)
	seedDLC(t, otherDLC, 104, 100, 1, "unclassified", "unknown", false, false)

	items, err := detectUnfinishedDLC(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if len(items) != 1 || items[0].UserGameID != game {
		t.Fatalf("items = %+v, want the game once", items)
	}
	if d := items[0].Detail; d == nil || *d != "Game 101, Game 102" {
		t.Errorf("detail = %v, want %q", d, "Game 101, Game 102")
	}

	ignore(t, userID, game, "unfinished-dlc")
	items, err = detectUnfinishedDLC(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("ignored game still flags: %+v", items)
	}
}

func TestUnfinishedDLCIsRegistered(t *testing.T) {
	if _, ok := Lookup("unfinished-dlc"); !ok {
		t.Fatal("unfinished-dlc is not in the registry")
	}
}
