package gameversion

import (
	"context"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/enum"
	"github.com/drzero42/nexorious/internal/testdb"
)

var testDB *bun.DB

func TestMain(m *testing.M) {
	testdb.Main(m, func(db *testdb.DB) error {
		testDB = db.DB
		return nil
	})
}

func TestForUserGame_IndependentStatusOnEveryRelatedVersion(t *testing.T) {
	ctx := context.Background()
	if err := testdb.Empty(ctx, testDB, "users", "games"); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := testDB.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO users (id, username, password_hash) VALUES ('u1', 'u1', 'x')`)
	exec(`INSERT INTO games (id, title, igdb_game_type, igdb_original_game_id, igdb_remake_of_game_id) VALUES
		(1, 'Original', 0, 1, NULL), (2, 'Port', 11, 1, NULL), (3, 'Remaster', 9, 3, 1)`)
	exec(`INSERT INTO user_games (id, user_id, game_id, play_status, completion_type, completion_status, mastery, retired) VALUES
		('original', 'u1', 1, 'completed', 'completable', 'completed', 'proficient', false),
		('port', 'u1', 2, 'in_progress', 'open_ended', 'incomplete', 'expert', true),
		('remaster', 'u1', 3, 'not_started', 'unclassified', 'unknown', NULL, false)`)
	exec(`INSERT INTO user_game_platforms (id, user_game_id, platform, last_played_at, hours_played, playtime_known) VALUES
		('original-copy', 'original', 'pc-windows', ?, 12, true), ('remaster-copy', 'remaster', 'pc-windows', NULL, 0, true)`,
		time.Now().UTC().Add(-time.Hour))

	got, err := ForUserGame(ctx, testDB, "u1", "original")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.OtherVersions) != 1 || len(got.Remakes) != 1 {
		t.Fatalf("related = %+v", got)
	}
	port := got.OtherVersions[0]
	if port.UserGameID != "port" || port.Engagement != enum.EngagementRetired || port.CompletionType != enum.CompletionTypeOpenEnded || port.CompletionStatus != enum.CompletionStatusIncomplete || port.Mastery == nil || *port.Mastery != enum.MasteryExpert || !port.Retired || port.PlayStatus != enum.PlayStatusInProgress {
		t.Errorf("port = %+v, want retired incomplete open-ended expert", port)
	}
	remaster := got.Remakes[0]
	if remaster.UserGameID != "remaster" || remaster.Engagement != enum.EngagementUnplayed || remaster.CompletionType != enum.CompletionTypeUnclassified || remaster.CompletionStatus != enum.CompletionStatusUnknown || remaster.Mastery != nil || remaster.Retired || remaster.PlayStatus != enum.PlayStatusNotStarted {
		t.Errorf("remaster = %+v, want unplayed with no known goals or mastery", remaster)
	}

	got, err = ForUserGame(ctx, testDB, "u1", "remaster")
	if err != nil {
		t.Fatal(err)
	}
	if got.RemakeOf == nil || len(got.RemakeOf.Versions) != 2 {
		t.Fatalf("remake-of = %+v", got.RemakeOf)
	}
	original := got.RemakeOf.Versions[0]
	if original.UserGameID != "original" || original.Engagement != enum.EngagementPlaying || original.CompletionType != enum.CompletionTypeCompletable || original.CompletionStatus != enum.CompletionStatusCompleted || original.Mastery == nil || *original.Mastery != enum.MasteryProficient || original.Retired || original.PlayStatus != enum.PlayStatusCompleted {
		t.Errorf("original = %+v, want completed and currently playing", original)
	}
}
