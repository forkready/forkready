package version

import "testing"

func TestCompare(t *testing.T) {
	// Each version is older than the next one.
	order := []string{"2.0.0", "10.0.0-alpha", "10.0.0-alpha.1", "10.0.0-beta.2", "10.0.0-beta.11", "10.0.0-rc.1", "10.0.0", "10.0.1", "10.1.0", "11.0.0"}
	for i := range order {
		for j := range order {
			a, err := Parse(order[i])
			if err != nil {
				t.Fatal(err)
			}
			b, _ := Parse(order[j])
			if got := a.Compare(b); (got < 0) != (i < j) || (got > 0) != (i > j) {
				t.Errorf("%s compared with %s = %d", order[i], order[j], got)
			}
		}
	}
	a, _ := Parse("1.0.0+build.5")
	b, _ := Parse("1.0.0")
	if a.Compare(b) != 0 {
		t.Error("build details should not count")
	}
}

func TestParseRefusesIncompleteVersions(t *testing.T) {
	for _, s := range []string{"", "17", "17.4", "^17.4.0", "v17.4.0", "17.4.x", "17.4.0-", "-1.0.0", "1.2.3.4", "link:../sdk"} {
		if v, err := Parse(s); err == nil {
			t.Errorf("%q was read as %+v", s, v)
		}
	}
}
