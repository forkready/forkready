// Package decider compares installed versions with the rules of an upgrade. It
// is the only place that decides what the tool says about a project.
package decider

import (
	"fmt"
	"strings"

	"github.com/forkready/forkready/internal/version"
	"github.com/forkready/forkready/rules"
)

// Result always says "appears": public code may differ from what a team runs.
type Result string

const (
	Ready    Result = "appears ready"
	NotReady Result = "appears not ready"
	Unknown  Result = "unknown"
)

// Finding is a result with its reason.
type Finding struct {
	Project string              `json:"project"`
	File    string              `json:"file,omitempty"`
	Result  Result              `json:"result"`
	Reason  string              `json:"reason"`
	Found   map[string][]string `json:"found,omitempty"`
}

// Decide compares every version that was found. If only some of them are new
// enough, the answer is Unknown, because the file does not say which one the
// running app uses.
func Decide(r rules.Rules, found map[string][]string) (Result, string) {
	var good, old, odd []string
	for _, sdk := range r.SDKs {
		need, err := version.Parse(sdk.Version)
		if err != nil {
			return Unknown, err.Error()
		}
		for _, text := range found[sdk.Name] {
			have, err := version.Parse(text)
			label := sdk.Name + " " + text
			switch {
			case err != nil:
				odd = append(odd, label)
			case have.Compare(need) < 0:
				label += ", older than " + sdk.Version
				if sdk.Note != "" {
					label += " (" + sdk.Note + ")"
				}
				old = append(old, label)
			default:
				good = append(good, label)
			}
		}
	}
	switch {
	case len(odd) > 0:
		return Unknown, "a version could not be read: " + strings.Join(odd, "; ")
	case len(good) == 0 && len(old) == 0:
		return Unknown, "no Stellar SDK was found in the lock file"
	case len(old) == 0:
		return Ready, strings.Join(good, "; ")
	case len(good) == 0:
		return NotReady, strings.Join(old, "; ")
	default:
		return Unknown, fmt.Sprintf("several versions are installed, and the file does not say which one is used: %s; %s",
			strings.Join(good, "; "), strings.Join(old, "; "))
	}
}
