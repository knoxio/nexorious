package usergame

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/db/migrations"
	"github.com/drzero42/nexorious/internal/db/models"
	"github.com/drzero42/nexorious/internal/enum"
)

type migrationAuditRow struct {
	Phase                string
	LegacyStatus         string
	Games                int
	Completed            int
	CompletedWithoutDate int
	Expert               int
	Retired              int
	RetiredWithoutDate   int
	Unclassified         int
	ReviewLegacy         int
}

func TestIndependentStatusMigrationPreservesLegacyClaims(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	user := seedUser(t)
	for i, raw := range enum.AllPlayStatuses() {
		ugID := seedUserGame(t, user, int32(1000+i))
		execT(t, `UPDATE user_games SET play_status = ? WHERE id = ?`, raw, ugID)
	}
	down, err := migrations.FS.ReadFile("20261228000002_independent_game_status.tx.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, err := migrations.FS.ReadFile("20261228000002_independent_game_status.tx.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	audit, err := os.ReadFile("../../scripts/game-status-migration-audit.sql")
	if err != nil {
		t.Fatal(err)
	}
	rollback := errors.New("rollback migration test")
	err = testDB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.ExecContext(ctx, string(down)); err != nil {
			return err
		}
		var expected []migrationAuditRow
		if err := tx.NewRaw(string(audit)).Scan(ctx, &expected); err != nil {
			return err
		}
		for i := range expected {
			if expected[i].Phase != "expected" {
				t.Fatalf("before migration audit phase: %+v", expected[i])
			}
			expected[i].Phase = "observed"
		}
		if _, err := tx.ExecContext(ctx, string(up)); err != nil {
			return err
		}
		var observed []migrationAuditRow
		if err := tx.NewRaw(string(audit)).Scan(ctx, &observed); err != nil {
			return err
		}
		if !slices.Equal(expected, observed) || len(observed) != len(enum.AllPlayStatuses()) {
			t.Fatalf("migration audit mismatch: expected %+v, observed %+v", expected, observed)
		}
		var games []models.UserGame
		if err := tx.NewSelect().Model(&games).Where("user_id = ?", user).Scan(ctx); err != nil {
			return err
		}
		if len(games) != len(enum.AllPlayStatuses()) {
			t.Fatalf("migrated %d rows, want %d", len(games), len(enum.AllPlayStatuses()))
		}
		for _, game := range games {
			if game.PlayStatus == nil || game.LegacyPlayStatus == nil || *game.PlayStatus != *game.LegacyPlayStatus {
				t.Fatalf("original status lost: %+v", game)
			}
			status := *game.PlayStatus
			beaten := status == enum.PlayStatusCompleted || status == enum.PlayStatusMastered || status == enum.PlayStatusDominated
			expert := status == enum.PlayStatusMastered || status == enum.PlayStatusDominated
			retired := status == enum.PlayStatusDropped || status == enum.PlayStatusNotInterested
			if (game.CompletionStatus == enum.CompletionStatusCompleted) != beaten ||
				(game.Mastery != nil && *game.Mastery == enum.MasteryExpert) != expert ||
				game.Retired != retired || game.CompletedAt != nil || game.RetiredAt != nil ||
				game.CompletionType != enum.CompletionTypeUnclassified {
				t.Errorf("bad legacy migration for %s: %+v", status, game)
			}
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("migration: %v", err)
	}
}

func TestIndependentStatusRemainsOnReplayAndSync(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	user := seedUser(t)
	id := seedUserGame(t, user, 1111)
	complete, mastery, kind := enum.CompletionStatusCompleted, enum.MasteryExpert, enum.CompletionTypeOpenEnded
	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := UpdateFields(ctx, testDB, UpdateFieldsParams{UserID: user, UserGameID: id, Status: StatusFields{
		CompletionType: &kind, CompletionStatus: &complete, CompletedAt: &date, Mastery: &mastery,
	}}); err != nil {
		t.Fatal(err)
	}
	if err := RecordProgress(ctx, testDB, ProgressParams{UserID: user, UserGameID: id, PlayStatus: enum.PlayStatusReplay}); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(ctx, testDB, AcquireParams{UserID: user, GameID: 1111, Mode: ModeUpsert}); err != nil {
		t.Fatal(err)
	}
	got := fetchUG(t, id)
	if got.CompletionStatus != complete || got.CompletionType != kind || got.Mastery == nil || *got.Mastery != mastery || got.CompletedAt == nil || !got.CompletedAt.Equal(date) {
		t.Fatalf("manual status lost after replay/sync: %+v", got)
	}
	if err := UpdateFields(ctx, testDB, UpdateFieldsParams{UserID: user, UserGameID: id, Status: StatusFields{Retired: boolptrUG(true)}}); err != nil {
		t.Fatal(err)
	}
	retired := fetchUG(t, id)
	if !retired.Retired || retired.RetiredAt == nil {
		t.Fatalf("retirement missing: %+v", retired)
	}
	if err := RecordProgress(ctx, testDB, ProgressParams{UserID: user, UserGameID: id, PlayStatus: enum.PlayStatusInProgress}); err != nil {
		t.Fatal(err)
	}
	if !fetchUG(t, id).Retired {
		t.Fatal("legacy activity restored retirement")
	}
	if err := UpdateFields(ctx, testDB, UpdateFieldsParams{UserID: user, UserGameID: id, Status: StatusFields{Retired: boolptrUG(false)}}); err != nil {
		t.Fatal(err)
	}
	restored := fetchUG(t, id)
	if restored.Retired || restored.RetiredAt != nil || restored.CompletedAt == nil {
		t.Fatalf("manual restoration lost status: %+v", restored)
	}
}

func TestIndependentStatusBulkOwnershipAndRollback(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	user, other := seedUser(t), seedUser(t)
	first, second, foreign := seedUserGame(t, user, 1201), seedUserGame(t, user, 1202), seedUserGame(t, other, 1203)
	complete, kind, expert := enum.CompletionStatusCompleted, enum.CompletionTypeCompletable, enum.MasteryExpert
	if err := UpdateFields(ctx, testDB, UpdateFieldsParams{UserID: user, UserGameID: first, Status: StatusFields{CompletionStatus: &complete}}); err != nil {
		t.Fatal(err)
	}
	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := SetPlayStatusBulk(ctx, testDB, BulkStatusParams{UserID: user, UserGameIDs: []string{first, second}, Status: StatusFields{CompletedAt: &date}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("want invalid completion date, got %v", err)
	}
	if got := fetchUG(t, first); got.CompletedAt != nil {
		t.Fatal("invalid bulk partially committed")
	}
	n, err := SetPlayStatusBulk(ctx, testDB, BulkStatusParams{UserID: user, UserGameIDs: []string{first, second, foreign}, Status: StatusFields{CompletionType: &kind, Mastery: &expert}})
	if err != nil || n != 2 {
		t.Fatalf("bulk: %d, %v", n, err)
	}
	got := fetchUG(t, second)
	if got.CompletionType != kind || got.Mastery == nil || *got.Mastery != expert || got.CompletionStatus != enum.CompletionStatusUnknown {
		t.Fatalf("expert incomplete/unknown cannot be represented: %+v", got)
	}
	if got := fetchUG(t, foreign); got.Mastery != nil || got.CompletionType != enum.CompletionTypeUnclassified {
		t.Fatal("bulk edited foreign row")
	}
}
