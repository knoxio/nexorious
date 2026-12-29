package librarysmells

import (
	"context"
	"testing"
)

func TestDetectOrphanGame(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	orphan := seedUserGame(t, userID, 1) // no platform, not wishlisted → flags
	clean := seedUserGame(t, userID, 2)  // has a platform → clean
	seedPlatform(t, clean, "pc-windows", "steam")
	wish := seedUserGame(t, userID, 3) // wishlisted, no platform → clean
	if _, err := testDB.NewRaw(`UPDATE user_games SET is_wishlisted = true WHERE id = ?`, wish).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	ignored := seedUserGame(t, userID, 4) // orphan but dismissed → suppressed
	ignore(t, userID, ignored, "orphan-game")

	items, err := detectOrphanGame(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	got := flaggedIDSet(items)
	if !got[orphan] {
		t.Error("orphan game should flag")
	}
	if got[clean] {
		t.Error("game with a platform must not flag")
	}
	if got[wish] {
		t.Error("wishlisted game with no platform must not flag")
	}
	if got[ignored] {
		t.Error("dismissed game must be suppressed")
	}
}

func TestDetectStorefrontLess(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	flagged := seedUserGame(t, userID, 1)
	seedPlatform(t, flagged, "pc-windows", "") // storefront NULL → flags
	clean := seedUserGame(t, userID, 2)
	seedPlatform(t, clean, "pc-windows", "steam")
	// A game with TWO storefront-less platform rows must still flag only once
	// (dedupe per game) — distinct platforms to satisfy the (ug, platform,
	// storefront) NULLS-NOT-DISTINCT unique index.
	multi := seedUserGame(t, userID, 3)
	seedPlatform(t, multi, "pc-windows", "")
	seedPlatform(t, multi, "playstation-5", "")

	items, err := detectStorefrontLess(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if !flaggedIDSet(items)[flagged] {
		t.Fatal("storefront-less platform should flag")
	}
	if flaggedIDSet(items)[clean] {
		t.Fatal("platform with a storefront must not flag")
	}
	n := 0
	for _, it := range items {
		if it.UserGameID == multi {
			n++
		}
	}
	if n != 1 {
		t.Errorf("a game with two storefront-less platforms should appear once, got %d", n)
	}
}

func TestDetectMissingOwnership(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	flagged := seedUserGame(t, userID, 1)
	seedPlatform(t, flagged, "pc-windows", "steam") // ownership_status NULL by default → flags
	clean := seedUserGame(t, userID, 2)
	owned := seedPlatform(t, clean, "pc-windows", "steam")
	if _, err := testDB.NewRaw(`UPDATE user_game_platforms SET ownership_status = 'owned' WHERE id = ?`, owned).Exec(ctx); err != nil {
		t.Fatal(err)
	}

	items, err := detectMissingOwnership(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if !flaggedIDSet(items)[flagged] {
		t.Fatal("missing ownership_status should flag")
	}
	if flaggedIDSet(items)[clean] {
		t.Fatal("row with ownership_status must not flag")
	}
}

func TestDetectInvalidStorefront(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	// pc-windows + nintendo-eshop is not a valid platform_storefronts pair.
	flagged := seedUserGame(t, userID, 1)
	seedPlatform(t, flagged, "pc-windows", "nintendo-eshop")
	clean := seedUserGame(t, userID, 2)
	seedPlatform(t, clean, "pc-windows", "steam") // valid pair
	nullRow := seedUserGame(t, userID, 3)
	seedPlatform(t, nullRow, "pc-windows", "") // NULL storefront → NOT this check's concern

	items, err := detectInvalidStorefront(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	got := flaggedIDSet(items)
	if !got[flagged] {
		t.Error("invalid (platform, storefront) pair should flag")
	}
	if got[clean] {
		t.Error("valid pair must not flag")
	}
	if got[nullRow] {
		t.Error("NULL storefront must not flag here (covered by storefront-less)")
	}
}

func TestDetectImpossibleAcquiredDate(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	setAcquired := func(platformID, date string) {
		if _, err := testDB.NewRaw(`UPDATE user_game_platforms SET acquired_date = ?::date WHERE id = ?`, date, platformID).Exec(ctx); err != nil {
			t.Fatal(err)
		}
	}
	setRelease := func(gameID int32, date string) {
		if _, err := testDB.NewRaw(`UPDATE games SET release_date = ?::date WHERE id = ?`, date, gameID).Exec(ctx); err != nil {
			t.Fatal(err)
		}
	}

	// future acquired date → flags
	future := seedUserGame(t, userID, 1)
	setAcquired(seedPlatform(t, future, "pc-windows", "steam"), "2099-01-01")

	// acquired before release → flags
	preRelease := seedUserGame(t, userID, 2)
	setRelease(2, "2020-01-01")
	setAcquired(seedPlatform(t, preRelease, "pc-windows", "steam"), "2019-01-01")

	// acquired after release, not future → clean
	ok := seedUserGame(t, userID, 3)
	setRelease(3, "2020-01-01")
	setAcquired(seedPlatform(t, ok, "pc-windows", "steam"), "2021-01-01")

	// acquired before "now" but game has no release date → clean (only future arm applies)
	noRelease := seedUserGame(t, userID, 4)
	setAcquired(seedPlatform(t, noRelease, "pc-windows", "steam"), "2010-01-01")

	items, err := detectImpossibleAcquiredDate(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	got := flaggedIDSet(items)
	if !got[future] {
		t.Error("future acquired date should flag")
	}
	if !got[preRelease] {
		t.Error("acquired-before-release should flag")
	}
	if got[ok] {
		t.Error("valid acquired date must not flag")
	}
	if got[noRelease] {
		t.Error("old date with no release_date must not flag")
	}
}

func TestDetectWishlistedYetOwned(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	setWish := func(ugID string) {
		if _, err := testDB.NewRaw(`UPDATE user_games SET is_wishlisted = true WHERE id = ?`, ugID).Exec(ctx); err != nil {
			t.Fatal(err)
		}
	}

	flagged := seedUserGame(t, userID, 1) // wishlisted + has a platform → flags
	setWish(flagged)
	seedPlatform(t, flagged, "pc-windows", "steam")

	pureWish := seedUserGame(t, userID, 2) // wishlisted, no platform → clean
	setWish(pureWish)

	owned := seedUserGame(t, userID, 3) // owned, not wishlisted → clean
	seedPlatform(t, owned, "pc-windows", "steam")

	items, err := detectWishlistedYetOwned(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	got := flaggedIDSet(items)
	if !got[flagged] {
		t.Error("wishlisted-yet-owned should flag")
	}
	if got[pureWish] {
		t.Error("pure wishlist entry must not flag")
	}
	if got[owned] {
		t.Error("owned non-wishlisted game must not flag")
	}
}

func setCompletion(t *testing.T, ugID, completionType, completionStatus string, retired bool) {
	t.Helper()
	if _, err := testDB.NewRaw(`UPDATE user_games SET completion_type = ?, completion_status = ?, retired = ? WHERE id = ?`,
		completionType, completionStatus, retired, ugID).Exec(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestDetectUnratedAfterFinishing(t *testing.T) {
	truncateAllTables(t)
	ctx := context.Background()
	userID := seedUser(t)

	unrated := seedUserGame(t, userID, 1)
	setCompletion(t, unrated, "completable", "completed", false)

	rated := seedUserGame(t, userID, 2)
	setCompletion(t, rated, "completable", "completed", false)
	if _, err := testDB.NewRaw(`UPDATE user_games SET personal_rating = 8 WHERE id = ?`, rated).Exec(ctx); err != nil {
		t.Fatal(err)
	}

	retiredIncomplete := seedUserGame(t, userID, 3)
	setCompletion(t, retiredIncomplete, "completable", "incomplete", true)

	expert := seedUserGame(t, userID, 4)
	setCompletion(t, expert, "open_ended", "unknown", false)
	if _, err := testDB.NewRaw(`UPDATE user_games SET mastery = 'expert' WHERE id = ?`, expert).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	retiredCompleted := seedUserGame(t, userID, 5)
	setCompletion(t, retiredCompleted, "completable", "completed", true)

	items, err := detectUnratedAfterBeating(ctx, testDB, userID)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	got := flaggedIDSet(items)
	if !got[unrated] || !got[retiredCompleted] || len(got) != 2 {
		t.Fatalf("flagged = %v, want explicitly completed unrated games %s and %s", got, unrated, retiredCompleted)
	}
}

func TestActivityAndAchievementEvidenceHaveNoStatusFix(t *testing.T) {
	for _, id := range []string{"played-but-not-started", "in-progress-untouched", "achievements-complete-not-dominated"} {
		if _, ok := Lookup(id); ok {
			t.Errorf("obsolete play status fix still available: %s", id)
		}
	}
}

func TestRegistryComplete(t *testing.T) {
	if len(Registry()) != 9 {
		t.Fatalf("expected 9 checks, got %d", len(Registry()))
	}
	seen := map[string]bool{}
	for _, c := range Registry() {
		if c.ID == "" || c.Title == "" || c.Description == "" {
			t.Errorf("check %q missing metadata", c.ID)
		}
		if seen[c.ID] {
			t.Errorf("duplicate check id %q", c.ID)
		}
		seen[c.ID] = true
		if c.Tier != TierInconsistency && c.Tier != TierSmell {
			t.Errorf("check %q has invalid tier %q", c.ID, c.Tier)
		}
		if c.Detect == nil {
			t.Errorf("check %q has nil Detect", c.ID)
		}
		// Apply takes user game ids, which do not name a storefront entry.
		if c.PerStorefrontEntry && c.Apply != nil {
			t.Errorf("check %q flags storefront entries but has an Apply", c.ID)
		}
	}
}
