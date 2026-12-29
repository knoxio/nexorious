package importer_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/drzero42/nexorious/internal/importer"
)

func TestExportGames_PreservesCopyActivity(t *testing.T) {
	exact := time.Date(2026, 12, 1, 3, 4, 5, 123456000, time.UTC)
	after, before := exact.Add(time.Hour), exact.Add(48*time.Hour)
	games := []importer.ExportGame{{
		IGDBID: 1, Title: "G",
		Platforms: []importer.ExportPlatform{{
			Platform:             new("pc-windows"),
			Storefront:           new("steam"),
			HoursPlayed:          new(3.5),
			PlaytimeKnown:        true,
			LastPlayedAt:         &exact,
			ActivityAfter:        &after,
			ActivityBefore:       &before,
			AchievementsUnlocked: new(6),
			AchievementsTotal:    new(12),
		}, {
			Platform:    new("pc-linux"),
			HoursPlayed: new(0.0),
		}},
	}}
	raw, err := json.Marshal(importer.NewExport(games, nil))
	if err != nil {
		t.Fatal(err)
	}
	upload, err := importer.ReadExport(raw)
	if err != nil {
		t.Fatal(err)
	}
	imported, skipped := importer.ExportGames(context.Background(), upload)
	if skipped != 0 || len(imported) != 1 || len(imported[0].Platforms) != 2 {
		t.Fatalf("imported %v, skipped %d", imported, skipped)
	}
	first := imported[0].Platforms[0]
	if !first.PlaytimeKnown || first.LastPlayedAt == nil || !first.LastPlayedAt.Equal(exact) ||
		first.ActivityAfter == nil || !first.ActivityAfter.Equal(after) ||
		first.ActivityBefore == nil || !first.ActivityBefore.Equal(before) {
		t.Errorf("activity did not round-trip: %+v", first)
	}
	if first.AchievementsUnlocked == nil || *first.AchievementsUnlocked != 6 ||
		first.AchievementsTotal == nil || *first.AchievementsTotal != 12 {
		t.Errorf("achievements did not round-trip: %+v", first)
	}
	if imported[0].Platforms[1].PlaytimeKnown {
		t.Error("ambiguous zero became known playtime")
	}
}
