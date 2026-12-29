package tasks_test

import (
	"testing"
	"time"

	"github.com/drzero42/nexorious/internal/db/models"
	"github.com/drzero42/nexorious/internal/worker/tasks"
)

func TestBuildJSONDoc_CopyActivity(t *testing.T) {
	exact := time.Date(2026, 12, 1, 3, 4, 5, 123456000, time.UTC)
	after, before := exact.Add(time.Hour), exact.Add(48*time.Hour)
	doc := tasks.BuildJSONDocForTest([]models.UserGame{{
		GameID: 1,
		Platforms: []models.UserGamePlatform{{
			Platform: new("pc-windows"), Storefront: new("steam"),
			PlaytimeKnown: true, HoursPlayed: new(3.5),
			LastPlayedAt: &exact, ActivityAfter: &after, ActivityBefore: &before,
			AchievementsUnlocked: new(6), AchievementsTotal: new(12),
		}},
	}}, nil)
	copy := doc.Games[0].Platforms[0]
	if !copy.PlaytimeKnown || copy.LastPlayedAt == nil || !copy.LastPlayedAt.Equal(exact) ||
		copy.ActivityAfter == nil || !copy.ActivityAfter.Equal(after) ||
		copy.ActivityBefore == nil || !copy.ActivityBefore.Equal(before) ||
		copy.AchievementsUnlocked == nil || *copy.AchievementsUnlocked != 6 ||
		copy.AchievementsTotal == nil || *copy.AchievementsTotal != 12 {
		t.Errorf("exported activity: %+v", copy)
	}
}
