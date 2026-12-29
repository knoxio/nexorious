package filter

import (
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/activity"
	"github.com/drzero42/nexorious/internal/enum"
)

type gameStatusFacet struct {
	key    string
	values []string
}

func gameStatusFacets() []gameStatusFacet {
	return []gameStatusFacet{
		{"engagement", enum.AllEngagements()},
		{"completion_type", enum.AllCompletionTypes()},
		{"completion_status", enum.AllCompletionStatuses()},
		{"mastery", enum.AllMasteryLevels()},
	}
}

// ValidateGameStatusFacets rejects invalid status values in saved filters,
// where silently dropping an invalid value could broaden pool membership.
func ValidateGameStatusFacets(params url.Values) error {
	for _, facet := range gameStatusFacets() {
		for _, value := range params[facet.key] {
			if !slices.Contains(facet.values, value) {
				return fmt.Errorf("invalid %s filter value %q", facet.key, value)
			}
		}
	}
	return nil
}

// ApplyGameStatusFacets combines independent status facets with AND; repeated values
// within an individual facet are alternatives. Unrecognised values are ignored.
func ApplyGameStatusFacets(fb *FilterBuilder, params url.Values, asOf time.Time) {
	for _, facet := range gameStatusFacets() {
		values := recognisedValues(params[facet.key], facet.values)
		if len(values) == 0 {
			continue
		}
		if facet.key == "engagement" {
			fb.AddWhere(func(q *bun.SelectQuery) *bun.SelectQuery {
				return q.Where(activity.EngagementSQL+" IN (?)", asOf, bun.List(values))
			})
			continue
		}
		fb.AddWhere(func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("? IN (?)", bun.Ident("ug."+facet.key), bun.List(values))
		})
	}
}

func recognisedValues(requested, allowed []string) []string {
	var values []string
	for _, value := range requested {
		if slices.Contains(allowed, value) && !slices.Contains(values, value) {
			values = append(values, value)
		}
	}
	return values
}
