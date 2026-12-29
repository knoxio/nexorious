// Package activity owns play-history evidence shared by user games and sync.
package activity

import "time"

// EngagementSQL is the derived engagement expression for the user game
// aliased ug, at the single timestamp bound by the caller.
const EngagementSQL = "game_engagement(ug.id, ?, (ug.completion_status = 'completed' OR ug.legacy_play_status IN ('replay','completed','mastered','dominated') OR ug.play_status IN ('replay','completed','mastered','dominated')) IS TRUE, ug.retired)"

// LastPlayedSQL is the latest exact play timestamp for the user game aliased
// ug, up to the single timestamp bound by the caller.
const LastPlayedSQL = "game_last_played(ug.id, ?)"

// ValidTimestamp reports whether a supplied activity timestamp is credible at
// the evaluation instant. The Unix epoch is a common storefront unset value.
func ValidTimestamp(value, asOf time.Time) bool {
	return value.After(time.Unix(0, 0)) && !value.After(asOf)
}

// Normalize converts credible activity evidence to UTC and drops invalid
// exact timestamps and incomplete, reversed or future observation windows.
func Normalize(exact, after, before *time.Time, asOf time.Time) (validExact, validAfter, validBefore *time.Time) {
	if exact != nil && ValidTimestamp(*exact, asOf) {
		validExact = new(exact.UTC())
	}
	if after != nil && before != nil && ValidTimestamp(*after, asOf) &&
		ValidTimestamp(*before, asOf) && !after.After(*before) {
		validAfter, validBefore = new(after.UTC()), new(before.UTC())
	}
	return
}
