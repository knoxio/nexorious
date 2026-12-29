package filter

import (
	"net/url"
	"testing"
)

func TestValidateGameStatusFacets(t *testing.T) {
	for _, key := range []string{"engagement", "completion_type", "completion_status", "mastery"} {
		if err := ValidateGameStatusFacets(url.Values{key: {"unsupported"}}); err == nil {
			t.Errorf("expected invalid %s to be rejected", key)
		}
	}
	if err := ValidateGameStatusFacets(url.Values{
		"engagement": {"active", "playing"}, "completion_type": {"open_ended"}, "mastery": {"expert"}, "completion_status": {"unknown"},
	}); err != nil {
		t.Fatal(err)
	}
}
