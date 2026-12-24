package decider

import (
	"testing"

	"github.com/forkready/forkready/rules"
)

func TestDecide(t *testing.T) {
	r := rules.Rules{SDKs: []rules.SDK{{Name: "new", Version: "17.3.0"}, {Name: "old", Version: "17.3.0", Note: "moved to new"}}}
	for _, tt := range []struct {
		name  string
		found map[string][]string
		want  Result
	}{
		{"exactly the listed version", map[string][]string{"new": {"17.3.0"}}, Ready},
		{"newer", map[string][]string{"new": {"18.0.0"}}, Ready},
		{"older", map[string][]string{"new": {"17.2.1"}}, NotReady},
		{"a test release of the listed version", map[string][]string{"new": {"17.3.0-rc.1"}}, NotReady},
		{"the retired package", map[string][]string{"old": {"13.3.0"}}, NotReady},
		{"new and old together", map[string][]string{"new": {"17.4.0", "14.0.0"}}, Unknown},
		{"new package and retired package", map[string][]string{"new": {"17.4.0"}, "old": {"13.3.0"}}, Unknown},
		{"nothing found", nil, Unknown},
		{"not a version", map[string][]string{"new": {"link:../sdk"}}, Unknown},
	} {
		if got, reason := Decide(r, tt.found); got != tt.want || reason == "" {
			t.Errorf("%s: got %q (%s), want %q", tt.name, got, reason, tt.want)
		}
	}
}
