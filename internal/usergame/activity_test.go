package usergame

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/drzero42/nexorious/internal/db/models"
	"github.com/drzero42/nexorious/internal/enum"
)

func readEngagement(t *testing.T, gameID string, asOf time.Time, historical, retired bool) enum.Engagement {
	t.Helper()
	var got enum.Engagement
	if err := testDB.NewRaw("SELECT game_engagement(?, ?, ?, ?)", gameID, asOf, historical, retired).
		Scan(context.Background(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestEngagementBoundaries(t *testing.T) {
	truncateAllTables(t)
	u := seedUser(t)
	ctx := context.Background()
	ug := seedUserGame(t, u, 600)
	playedAt := time.Date(2026, 1, 1, 14, 0, 0, 0, time.UTC)
	if _, err := AddPlatform(ctx, testDB, AddPlatformParams{UserID: u, UserGameID: ug,
		Platform: PlatformInput{Platform: strptr("pc-windows"), Storefront: strptr("steam"), LastPlayedAt: &playedAt}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		age  time.Duration
		want enum.Engagement
	}{
		{0, enum.EngagementPlaying},
		{14*24*time.Hour - time.Second, enum.EngagementPlaying},
		{14 * 24 * time.Hour, enum.EngagementActive},
		{30*24*time.Hour - time.Second, enum.EngagementActive},
		{30 * 24 * time.Hour, enum.EngagementRecentlyPlayed},
		{180*24*time.Hour - time.Second, enum.EngagementRecentlyPlayed},
		{180 * 24 * time.Hour, enum.EngagementParked},
	} {
		asOf := playedAt.Add(tc.age).In(time.FixedZone("UTC+5", 5*60*60))
		if got := readEngagement(t, ug, asOf, false, false); got != tc.want {
			t.Errorf("age %v: got %q, want %q", tc.age, got, tc.want)
		}
	}
	if got := readEngagement(t, ug, playedAt, true, true); got != enum.EngagementRetired {
		t.Errorf("retirement: got %q", got)
	}
}

func TestEngagementEvidenceAcrossCopies(t *testing.T) {
	truncateAllTables(t)
	u := seedUser(t)
	ug := seedUserGame(t, u, 600)
	ctx := context.Background()
	asOf := time.Now().UTC()
	check := func(want enum.Engagement) {
		t.Helper()
		if got := readEngagement(t, ug, asOf, false, false); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	check(enum.EngagementUnknown)
	if got := readEngagement(t, ug, asOf, true, false); got != enum.EngagementPlayedPreviously {
		t.Errorf("historical evidence alone: got %q", got)
	}
	known, err := AddPlatform(ctx, testDB, AddPlatformParams{UserID: u, UserGameID: ug,
		Platform: PlatformInput{Platform: strptr("pc-windows"), Storefront: strptr("steam"), HoursPlayed: fptr(0)}})
	if err != nil {
		t.Fatal(err)
	}
	check(enum.EngagementUnplayed)
	unknown, err := AddPlatform(ctx, testDB, AddPlatformParams{UserID: u, UserGameID: ug,
		Platform: PlatformInput{Platform: strptr("pc-windows"), Storefront: strptr("gog")}})
	if err != nil {
		t.Fatal(err)
	}
	check(enum.EngagementUnknown)
	update := func(copyID string, fields PlatformInput) {
		t.Helper()
		if err := UpdatePlatform(ctx, testDB, UpdatePlatformParams{
			UserGameID: ug, UserID: u, PlatformID: copyID, Fields: fields,
		}); err != nil {
			t.Fatal(err)
		}
	}
	update(unknown.PlatformID, PlatformInput{HoursPlayed: fptr(25)})
	check(enum.EngagementPlayedPreviously)
	older := asOf.Add(-200 * 24 * time.Hour)
	update(unknown.PlatformID, PlatformInput{LastPlayedAt: &older})
	check(enum.EngagementParked)
	newer := asOf.Add(-2 * time.Hour)
	update(known.PlatformID, PlatformInput{LastPlayedAt: &newer})
	check(enum.EngagementPlaying)
	var lastPlayed time.Time
	if err := testDB.NewRaw("SELECT game_last_played(?, ?)", ug, asOf).Scan(ctx, &lastPlayed); err != nil {
		t.Fatal(err)
	}
	if lastPlayed.Sub(newer).Abs() > time.Microsecond {
		t.Errorf("last played = %v, want %v", lastPlayed, newer)
	}
	update(known.PlatformID, PlatformInput{ClearLastPlayedAt: true})
	check(enum.EngagementParked)

	future := asOf.Add(time.Hour)
	if err := UpdatePlatform(ctx, testDB, UpdatePlatformParams{UserGameID: ug, UserID: u,
		PlatformID: known.PlatformID, Fields: PlatformInput{LastPlayedAt: &future}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("future activity = %v, want validation error", err)
	}
}

func TestAcquisitionMergesActivityConservatively(t *testing.T) {
	truncateAllTables(t)
	u := seedUser(t)
	seedGame(t, 600, "Library title")
	ctx := context.Background()
	asOf := time.Now().UTC().Truncate(time.Second)
	acquire := func(fields PlatformInput) string {
		t.Helper()
		fields.Platform = strptr("pc-windows")
		fields.Storefront = strptr("steam")
		fields.SyncFromSource = true
		result, err := Acquire(ctx, testDB, AcquireParams{UserID: u, GameID: 600,
			Mode: ModeUpsert, Platforms: []PlatformInput{fields}})
		if err != nil {
			t.Fatal(err)
		}
		return result.UserGameID
	}
	gameID := acquire(PlatformInput{HoursPlayed: fptr(10)})
	if got := readEngagement(t, gameID, asOf, false, false); got != enum.EngagementPlayedPreviously {
		t.Errorf("initial import = %q", got)
	}
	acquire(PlatformInput{HoursPlayed: fptr(11)})
	if got := readEngagement(t, gameID, asOf, false, false); got != enum.EngagementPlayedPreviously {
		t.Errorf("undated new play = %q", got)
	}
	recent := asOf.Add(-time.Hour)
	acquire(PlatformInput{LastPlayedAt: &recent})
	older := asOf.Add(-24 * time.Hour)
	acquire(PlatformInput{LastPlayedAt: &older})
	future := asOf.Add(24 * time.Hour)
	acquire(PlatformInput{LastPlayedAt: &future})
	acquire(PlatformInput{})
	var copy models.UserGamePlatform
	if err := testDB.NewSelect().Model(&copy).Where("user_game_id = ?", gameID).Scan(ctx); err != nil {
		t.Fatal(err)
	}
	if copy.LastPlayedAt == nil || !copy.LastPlayedAt.Equal(recent) {
		t.Fatalf("last_played_at = %v, want %v", copy.LastPlayedAt, recent)
	}
	if copy.HoursPlayed == nil || *copy.HoursPlayed != 11 || !copy.PlaytimeKnown {
		t.Errorf("stored playtime = %v, known = %t", copy.HoursPlayed, copy.PlaytimeKnown)
	}
	if got := readEngagement(t, gameID, asOf, false, false); got != enum.EngagementPlaying {
		t.Errorf("observed exact play = %q", got)
	}
}

func TestEngagementObservationBounds(t *testing.T) {
	truncateAllTables(t)
	u := seedUser(t)
	ug := seedUserGame(t, u, 600)
	ctx := context.Background()
	asOf := time.Now().UTC().Truncate(time.Second)
	after, before := asOf.Add(-20*24*time.Hour), asOf.Add(-13*24*time.Hour)
	_, err := AddPlatform(ctx, testDB, AddPlatformParams{UserID: u, UserGameID: ug,
		Platform: PlatformInput{
			Platform: strptr("pc-windows"), Storefront: strptr("steam"),
			ActivityAfter: &after, ActivityBefore: &before,
		}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		at   time.Time
		want enum.Engagement
	}{
		{asOf, enum.EngagementPlayedPreviously},
		{asOf.Add(2 * 24 * time.Hour), enum.EngagementActive},
		{asOf.Add(200 * 24 * time.Hour), enum.EngagementParked},
	} {
		if got := readEngagement(t, ug, tc.at, false, false); got != tc.want {
			t.Errorf("at %v: got %q, want %q", tc.at, got, tc.want)
		}
	}
	var exact *time.Time
	if err := testDB.NewRaw("SELECT game_last_played(?, ?)", ug, asOf).Scan(ctx, &exact); err != nil {
		t.Fatal(err)
	}
	if exact != nil {
		t.Errorf("uncertain observations should not manufacture an exact date, got %v", exact)
	}
}
