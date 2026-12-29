package filter

import (
	"net/url"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/activity"
	"github.com/drzero42/nexorious/internal/enum"
)

// ApplyGameStatusFacets combines independent status facets with AND; repeated values
// within an individual facet are alternatives. Unrecognised values are ignored.
func ApplyGameStatusFacets(fb *FilterBuilder, params url.Values, asOf time.Time) {
	engagement := recognisedValues(params["engagement"], enum.AllEngagements())
	if len(engagement) > 0 {
		fb.AddWhere(func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where(activity.EngagementSQL+" IN (?)", asOf, bun.List(engagement))
		})
	}
	for _, facet := range []struct {
		key    string
		values []string
	}{
		{"completion_type", enum.AllCompletionTypes()},
		{"completion_status", enum.AllCompletionStatuses()},
		{"mastery", enum.AllMasteryLevels()},
	} {
		values := recognisedValues(params[facet.key], facet.values)
		if len(values) == 0 {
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
