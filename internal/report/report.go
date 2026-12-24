// Package report prints findings for people or for other programs.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/forkready/forkready/internal/decider"
	"github.com/forkready/forkready/rules"
)

// Text prints findings for a person, with a count of each result. Unknown is
// counted on its own, because it is not the same as not ready.
func Text(w io.Writer, r rules.Rules, findings []decider.Finding) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Protocol %d (on mainnet since %s)\n", r.Protocol, r.MainnetDate)
	count := map[decider.Result]int{}
	for _, f := range findings {
		count[f.Result]++
		fmt.Fprintf(&b, "  %s: %s\n    %s\n", f.Project, f.Result, f.Reason)
	}
	fmt.Fprintf(&b, "%d appear ready, %d appear not ready, %d unknown\nVersions from %s\n",
		count[decider.Ready], count[decider.NotReady], count[decider.Unknown], r.Source)
	_, err := io.WriteString(w, b.String())
	return err
}

// JSON prints everything for another program. An empty list is [], not null.
func JSON(w io.Writer, r rules.Rules, findings []decider.Finding) error {
	if findings == nil {
		findings = []decider.Finding{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Rules    rules.Rules       `json:"rules"`
		Findings []decider.Finding `json:"findings"`
	}{r, findings})
}
