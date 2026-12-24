// Package version compares version numbers such as 17.4.0 and 17.4.0-rc.1.
package version

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
)

// Version is a version number in the form that npm uses.
type Version struct {
	Major, Minor, Patch int
	// Pre is the part after a dash, such as rc.1. It is empty for a release.
	Pre string
}

// Parse reads a complete version. Ranges such as ^17.0.0 are refused, because
// they do not say which version is really installed.
func Parse(s string) (Version, error) {
	core, _, _ := strings.Cut(s, "+") // build details do not count
	core, pre, hasPre := strings.Cut(core, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 || (hasPre && pre == "") {
		return Version{}, fmt.Errorf("%q is not a complete version", s)
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return Version{}, fmt.Errorf("%q is not a complete version", s)
		}
		n[i] = int(v)
	}
	return Version{n[0], n[1], n[2], pre}, nil
}

// Compare returns a negative number if v is older than w, zero if they are
// equal and a positive number if v is newer.
func (v Version) Compare(w Version) int {
	if c := cmp.Or(cmp.Compare(v.Major, w.Major), cmp.Compare(v.Minor, w.Minor), cmp.Compare(v.Patch, w.Patch)); c != 0 {
		return c
	}
	// 17.4.0-rc.1 comes before 17.4.0.
	switch {
	case v.Pre == w.Pre:
		return 0
	case v.Pre == "":
		return 1
	case w.Pre == "":
		return -1
	}
	return comparePre(strings.Split(v.Pre, "."), strings.Split(w.Pre, "."))
}

func comparePre(a, b []string) int {
	for i := range min(len(a), len(b)) {
		x, errX := strconv.ParseUint(a[i], 10, 63)
		y, errY := strconv.ParseUint(b[i], 10, 63)
		c := 0
		switch {
		case errX == nil && errY == nil:
			c = cmp.Compare(x, y)
		case errX == nil: // a number comes before a word
			c = -1
		case errY == nil:
			c = 1
		default:
			c = cmp.Compare(a[i], b[i])
		}
		if c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}
