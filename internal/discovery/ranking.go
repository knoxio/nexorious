// Package discovery ranks games in a user's collection for separate play intents.
package discovery

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/drzero42/nexorious/internal/enum"
)

// Candidate is the available evidence for an owned or accessible game.
// Mastery and engagement are independent from explicit preference.
type Candidate struct {
	ID               string                `bun:"id"`
	Title            string                `bun:"title"`
	CoverArtURL      *string               `bun:"cover_art_url"`
	Genre            *string               `bun:"genre"`
	PersonalRating   *int32                `bun:"personal_rating"`
	IsLoved          bool                  `bun:"is_loved"`
	CompletionType   enum.CompletionType   `bun:"completion_type"`
	CompletionStatus enum.CompletionStatus `bun:"completion_status"`
	Mastery          *enum.Mastery         `bun:"mastery"`
	Engagement       enum.Engagement       `bun:"engagement"`
	LastPlayed       *time.Time            `bun:"last_played"`
	Retired          bool                  `bun:"retired"`
}

// Reason explains a recommendation using observed evidence. Genre, if present,
// names the matching catalog genre in its own metadata.
type Reason struct {
	Code  string `json:"code"`
	Genre string `json:"genre,omitempty"`
}

// Recommendation is a candidate and its supporting reasons, in display order.
type Recommendation struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	CoverArtURL *string  `json:"cover_art_url"`
	Reasons     []Reason `json:"reasons"`
}

// Groups separates recommendations by the user's reason for picking a game.
// Empty groups are serialized as arrays.
type Groups struct {
	Resume     []Recommendation `json:"resume"`
	Rediscover []Recommendation `json:"rediscover"`
	Unplayed   []Recommendation `json:"unplayed"`
}

type intent string

const (
	resume     intent = "resume"
	rediscover intent = "rediscover"
	unplayed   intent = "unplayed"
)

type ranked struct {
	item       Recommendation
	preference int
	lastPlayed *time.Time
}

type genreSignal struct {
	preferred int
	expert    int
}

// Rank recommends up to limit games per intent. A game's rating and loved
// status outrank shared genre evidence. Expertise is a weaker contextual match,
// never a substitute for direct enjoyment. An unrated game without matching
// metadata remains eligible with no inferred preference. Completion supplies
// context for goals and replay, without changing the preference order.
func Rank(candidates []Candidate, limit int) Groups {
	matches := collectGenreSignals(candidates)
	byIntent := make(map[intent][]ranked)
	for _, candidate := range candidates {
		group, baseReason := classify(candidate)
		if group == "" {
			continue
		}
		preference, extraReason := preferenceFor(candidate, matches)
		item := Recommendation{
			ID: candidate.ID, Title: candidate.Title, CoverArtURL: candidate.CoverArtURL,
			Reasons: []Reason{{Code: baseReason}},
		}
		if extraReason.Code != "" {
			item.Reasons = append(item.Reasons, extraReason)
		}
		if goal := goalReason(candidate, group); goal != "" {
			item.Reasons = append(item.Reasons, Reason{Code: goal})
		}
		byIntent[group] = append(byIntent[group], ranked{item, preference, candidate.LastPlayed})
	}
	return Groups{
		Resume:     top(byIntent[resume], limit, true),
		Rediscover: top(byIntent[rediscover], limit, false),
		Unplayed:   top(byIntent[unplayed], limit, false),
	}
}

func classify(candidate Candidate) (intent, string) {
	if candidate.Retired {
		return "", ""
	}
	switch candidate.Engagement {
	case enum.EngagementPlaying, enum.EngagementActive:
		return resume, "recent_activity"
	case enum.EngagementParked:
		return rediscover, "parked"
	case enum.EngagementUnplayed:
		return unplayed, "unplayed"
	default:
		return "", ""
	}
}

func goalReason(candidate Candidate, group intent) string {
	if group != unplayed && candidate.CompletionStatus == enum.CompletionStatusCompleted {
		return "completed_goal"
	}
	if group != unplayed && candidate.CompletionType == enum.CompletionTypeCompletable && candidate.CompletionStatus == enum.CompletionStatusIncomplete {
		return "unfinished_goal"
	}
	if candidate.CompletionType == enum.CompletionTypeOpenEnded {
		return "open_ended"
	}
	return ""
}

func isDisliked(candidate Candidate) bool {
	return candidate.PersonalRating != nil && *candidate.PersonalRating <= 2
}

func isPreferred(candidate Candidate) bool {
	return !isDisliked(candidate) && (candidate.IsLoved || (candidate.PersonalRating != nil && *candidate.PersonalRating >= 4))
}

func isExpert(candidate Candidate) bool {
	return !isDisliked(candidate) && candidate.Mastery != nil && *candidate.Mastery == enum.MasteryExpert
}

func genreNames(genre *string) []string {
	if genre == nil {
		return nil
	}
	var names []string
	for value := range strings.SplitSeq(*genre, ",") {
		if name := strings.TrimSpace(value); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func collectGenreSignals(candidates []Candidate) map[string]genreSignal {
	matches := make(map[string]genreSignal)
	for _, candidate := range candidates {
		if candidate.Retired || candidate.Engagement == enum.EngagementRetired {
			continue
		}
		for _, genre := range genreNames(candidate.Genre) {
			signal := matches[genre]
			if isPreferred(candidate) {
				signal.preferred++
			}
			if isExpert(candidate) {
				signal.expert++
			}
			matches[genre] = signal
		}
	}
	return matches
}

func preferenceFor(candidate Candidate, matches map[string]genreSignal) (int, Reason) {
	if isDisliked(candidate) {
		return -1, Reason{}
	}
	if candidate.IsLoved {
		return 4, Reason{Code: "loved"}
	}
	if isPreferred(candidate) {
		return 3, Reason{Code: "rated_highly"}
	}
	var bestExpert string
	for _, genre := range genreNames(candidate.Genre) {
		signal := matches[genre]
		if signal.preferred > 0 {
			return 2, Reason{Code: "preferred_genre", Genre: genre}
		}
		if isExpert(candidate) {
			signal.expert-- // Only a related game supplies a genre match.
		}
		if signal.expert > 0 && bestExpert == "" {
			bestExpert = genre
		}
	}
	if bestExpert != "" {
		return 1, Reason{Code: "related_expertise", Genre: bestExpert}
	}
	return 0, Reason{}
}

func top(items []ranked, limit int, byRecent bool) []Recommendation {
	slices.SortFunc(items, func(a, b ranked) int {
		if order := cmp.Compare(b.preference, a.preference); order != 0 {
			return order
		}
		if byRecent && a.lastPlayed != nil && b.lastPlayed != nil {
			if order := b.lastPlayed.Compare(*a.lastPlayed); order != 0 {
				return order
			}
		}
		if byRecent && (a.lastPlayed != nil) != (b.lastPlayed != nil) {
			if a.lastPlayed != nil {
				return -1
			}
			return 1
		}
		if order := cmp.Compare(strings.ToLower(a.item.Title), strings.ToLower(b.item.Title)); order != 0 {
			return order
		}
		return cmp.Compare(a.item.ID, b.item.ID)
	})
	limit = min(max(limit, 0), len(items))
	out := make([]Recommendation, 0, limit)
	for _, item := range items[:limit] {
		out = append(out, item.item)
	}
	return out
}
