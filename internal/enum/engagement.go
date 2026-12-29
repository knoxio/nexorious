package enum

// Engagement is a game owner's derived recency or manual retirement status.
type Engagement string

const (
	EngagementPlaying          Engagement = "playing"
	EngagementActive           Engagement = "active"
	EngagementRecentlyPlayed   Engagement = "recently_played"
	EngagementParked           Engagement = "parked"
	EngagementPlayedPreviously Engagement = "played_previously"
	EngagementUnplayed         Engagement = "unplayed"
	EngagementUnknown          Engagement = "unknown"
	EngagementRetired          Engagement = "retired"
)

// Valid reports whether e is a recognized engagement value.
func (e Engagement) Valid() bool {
	switch e {
	case EngagementPlaying, EngagementActive, EngagementRecentlyPlayed,
		EngagementParked, EngagementPlayedPreviously, EngagementUnplayed,
		EngagementUnknown, EngagementRetired:
		return true
	}
	return false
}

// AllEngagements returns the supported values in display order.
func AllEngagements() []string {
	return []string{
		string(EngagementPlaying),
		string(EngagementActive),
		string(EngagementRecentlyPlayed),
		string(EngagementParked),
		string(EngagementPlayedPreviously),
		string(EngagementUnplayed),
		string(EngagementUnknown),
		string(EngagementRetired),
	}
}
