package discovery

import (
	"reflect"
	"testing"
	"time"

	"github.com/drzero42/nexorious/internal/enum"
)

func ptr[T any](v T) *T { return &v }

func ids(items []Recommendation) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}

func TestRankSeparatesIntentsAndExcludesRetiredUnknown(t *testing.T) {
	candidates := []Candidate{
		{ID: "completed-replay", Engagement: enum.EngagementPlaying},
		{ID: "active", Engagement: enum.EngagementActive},
		{ID: "parked-open-ended", Engagement: enum.EngagementParked},
		{ID: "new", Engagement: enum.EngagementUnplayed},
		{ID: "recent", Engagement: enum.EngagementRecentlyPlayed},
		{ID: "historic", Engagement: enum.EngagementPlayedPreviously},
		{ID: "retired", Engagement: enum.EngagementRetired, IsLoved: true},
		{ID: "manual-retired", Retired: true, Engagement: enum.EngagementPlaying, IsLoved: true},
		{ID: "unknown", Engagement: enum.EngagementUnknown},
	}
	out := Rank(candidates, 6)
	if got, want := ids(out.Resume), []string{"active", "completed-replay"}; !reflect.DeepEqual(got, want) {
		t.Errorf("resume = %v, want %v", got, want)
	}
	if got, want := ids(out.Rediscover), []string{"parked-open-ended"}; !reflect.DeepEqual(got, want) {
		t.Errorf("rediscover = %v, want %v", got, want)
	}
	if got, want := ids(out.Unplayed), []string{"new"}; !reflect.DeepEqual(got, want) {
		t.Errorf("unplayed = %v, want %v", got, want)
	}
	if len(Rank(candidates, 1).Resume) != 1 || len(Rank(candidates, 0).Resume) != 0 {
		t.Fatal("limit not applied by intent")
	}
}

func TestRankUsesPreferenceBeforeMasteryAndNoSelfEvidence(t *testing.T) {
	candidates := []Candidate{
		{ID: "rated-owned", Title: "Z", Engagement: enum.EngagementUnplayed, PersonalRating: ptr(int32(4))},
		{ID: "related-preferred", Title: "Z", Engagement: enum.EngagementUnplayed, Genre: ptr("Simulation")},
		{ID: "related-expert", Title: "Z", Engagement: enum.EngagementUnplayed, Genre: ptr("Puzzle")},
		{ID: "unrelated", Title: "A", Engagement: enum.EngagementUnplayed, Genre: ptr("Adventure")},
		{ID: "expert-self", Title: "B", Engagement: enum.EngagementUnplayed, Genre: ptr("Fighting"), Mastery: ptr(enum.MasteryExpert)},
		{ID: "related-to-disliked", Title: "C", Engagement: enum.EngagementUnplayed, Genre: ptr("Racing")},
		{ID: "related-to-retired", Title: "D", Engagement: enum.EngagementUnplayed, Genre: ptr("Shooter")},
		{ID: "expert-disliked", Title: "A", Engagement: enum.EngagementUnplayed, Genre: ptr("Racing"), Mastery: ptr(enum.MasteryExpert), PersonalRating: ptr(int32(1))},
		{ID: "liked-source", Engagement: enum.EngagementParked, Genre: ptr("Simulation, Simulation"), IsLoved: true},
		{ID: "neutral-expert-source", Engagement: enum.EngagementParked, Genre: ptr("Puzzle"), Mastery: ptr(enum.MasteryExpert)},
		{ID: "retired-source", Engagement: enum.EngagementRetired, Genre: ptr("Shooter"), IsLoved: true, Mastery: ptr(enum.MasteryExpert)},
	}
	got := Rank(candidates, 10).Unplayed
	want := []string{"rated-owned", "related-preferred", "related-expert", "unrelated", "expert-self", "related-to-disliked", "related-to-retired", "expert-disliked"}
	if !reflect.DeepEqual(ids(got), want) {
		t.Fatalf("ranking = %v, want %v", ids(got), want)
	}
	if !reflect.DeepEqual(got[1].Reasons, []Reason{{Code: "unplayed"}, {Code: "preferred_genre", Genre: "Simulation"}}) ||
		!reflect.DeepEqual(got[2].Reasons, []Reason{{Code: "unplayed"}, {Code: "related_expertise", Genre: "Puzzle"}}) {
		t.Fatalf("incorrect reasons: %v %v", got[1].Reasons, got[2].Reasons)
	}
	for _, item := range got[3:] {
		if len(item.Reasons) != 1 {
			t.Errorf("%s has unsupported preference reason: %v", item.ID, item.Reasons)
		}
	}
}

func TestRankResumeRecencyTieAndParkedDoesNotPenalizeAge(t *testing.T) {
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := old.Add(time.Hour)
	candidates := []Candidate{
		{ID: "resume-older", Title: "A", Engagement: enum.EngagementPlaying, LastPlayed: &old},
		{ID: "resume-newer", Title: "Z", Engagement: enum.EngagementActive, LastPlayed: &newer},
		{ID: "parked-older", Title: "A", Engagement: enum.EngagementParked, LastPlayed: &old},
		{ID: "parked-newer", Title: "Z", Engagement: enum.EngagementParked, LastPlayed: &newer},
	}
	out := Rank(candidates, 6)
	if got, want := ids(out.Resume), []string{"resume-newer", "resume-older"}; !reflect.DeepEqual(got, want) {
		t.Errorf("resume = %v, want %v", got, want)
	}
	if got, want := ids(out.Rediscover), []string{"parked-older", "parked-newer"}; !reflect.DeepEqual(got, want) {
		t.Errorf("parked = %v, want %v", got, want)
	}
}

func TestRankIncludesExplicitGoalContextWithoutPenalizingReplay(t *testing.T) {
	candidates := []Candidate{
		{ID: "completed", Title: "Z", Engagement: enum.EngagementPlaying, CompletionType: enum.CompletionTypeCompletable, CompletionStatus: enum.CompletionStatusCompleted, IsLoved: true},
		{ID: "finite-incomplete", Title: "A", Engagement: enum.EngagementPlaying, CompletionType: enum.CompletionTypeCompletable, CompletionStatus: enum.CompletionStatusIncomplete},
		{ID: "open-expert", Engagement: enum.EngagementParked, CompletionType: enum.CompletionTypeOpenEnded, CompletionStatus: enum.CompletionStatusIncomplete, Mastery: ptr(enum.MasteryExpert)},
		{ID: "unknown-goal", Title: "B", Engagement: enum.EngagementPlaying, CompletionType: enum.CompletionTypeCompletable, CompletionStatus: enum.CompletionStatusUnknown},
		{ID: "new-open", Engagement: enum.EngagementUnplayed, CompletionType: enum.CompletionTypeOpenEnded, CompletionStatus: enum.CompletionStatusUnknown},
		{ID: "completed-parked", Engagement: enum.EngagementParked, CompletionType: enum.CompletionTypeCompletable, CompletionStatus: enum.CompletionStatusCompleted},
	}
	out := Rank(candidates, 10)
	if got, want := ids(out.Resume), []string{"completed", "finite-incomplete", "unknown-goal"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("resume = %v, want %v", got, want)
	}
	wants := map[string][]Reason{
		"completed":         {{Code: "recent_activity"}, {Code: "loved"}, {Code: "completed_goal"}},
		"finite-incomplete": {{Code: "recent_activity"}, {Code: "unfinished_goal"}},
		"open-expert":       {{Code: "parked"}, {Code: "open_ended"}},
		"unknown-goal":      {{Code: "recent_activity"}},
		"new-open":          {{Code: "unplayed"}, {Code: "open_ended"}},
		"completed-parked":  {{Code: "parked"}, {Code: "completed_goal"}},
	}
	for _, group := range [][]Recommendation{out.Resume, out.Rediscover, out.Unplayed} {
		for _, item := range group {
			if !reflect.DeepEqual(item.Reasons, wants[item.ID]) {
				t.Errorf("%s reasons = %v, want %v", item.ID, item.Reasons, wants[item.ID])
			}
			delete(wants, item.ID)
		}
	}
	if len(wants) != 0 {
		t.Errorf("missing recommendations: %v", wants)
	}
}
