package enum

// CompletionType describes whether a game has a finite goal.
type CompletionType string

const (
	CompletionTypeUnclassified CompletionType = "unclassified"
	CompletionTypeCompletable  CompletionType = "completable"
	CompletionTypeOpenEnded    CompletionType = "open_ended"
)

// Valid reports whether t is a supported completion type.
func (t CompletionType) Valid() bool {
	switch t {
	case CompletionTypeUnclassified, CompletionTypeCompletable, CompletionTypeOpenEnded:
		return true
	}
	return false
}

// CompletionStatus records a user's explicit assessment of goal completion.
type CompletionStatus string

const (
	CompletionStatusUnknown    CompletionStatus = "unknown"
	CompletionStatusIncomplete CompletionStatus = "incomplete"
	CompletionStatusCompleted  CompletionStatus = "completed"
)

// Valid reports whether s is a supported completion status.
func (s CompletionStatus) Valid() bool {
	switch s {
	case CompletionStatusUnknown, CompletionStatusIncomplete, CompletionStatusCompleted:
		return true
	}
	return false
}

// Mastery records optional, self-assessed expertise at a game.
type Mastery string

const (
	MasteryUnfamiliar Mastery = "unfamiliar"
	MasteryFamiliar   Mastery = "familiar"
	MasteryProficient Mastery = "proficient"
	MasteryExpert     Mastery = "expert"
)

// Valid reports whether m is a supported mastery level.
func (m Mastery) Valid() bool {
	switch m {
	case MasteryUnfamiliar, MasteryFamiliar, MasteryProficient, MasteryExpert:
		return true
	}
	return false
}

// AllCompletionTypes returns the supported values in display order.
func AllCompletionTypes() []string {
	return []string{string(CompletionTypeUnclassified), string(CompletionTypeCompletable), string(CompletionTypeOpenEnded)}
}

// AllCompletionStatuses returns the supported values in display order.
func AllCompletionStatuses() []string {
	return []string{string(CompletionStatusUnknown), string(CompletionStatusIncomplete), string(CompletionStatusCompleted)}
}

// AllMasteryLevels returns the supported values in ascending order.
func AllMasteryLevels() []string {
	return []string{string(MasteryUnfamiliar), string(MasteryFamiliar), string(MasteryProficient), string(MasteryExpert)}
}
