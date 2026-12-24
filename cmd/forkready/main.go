// Command forkready shows which projects appear ready for a Stellar network
// upgrade.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/forkready/forkready/internal/collector"
	"github.com/forkready/forkready/internal/decider"
	"github.com/forkready/forkready/internal/lockfile"
	"github.com/forkready/forkready/internal/report"
	"github.com/forkready/forkready/internal/sample"
	"github.com/forkready/forkready/rules"
)

const usage = `forkready shows which projects appear ready for a Stellar network upgrade.

Usage:
  forkready check [--protocol N] [--list FILE] [--json] [project...]
  forkready check --sample [--json]

A project is a folder on your computer or a public GitHub repository written as
owner/name. Flags go before projects.
  --protocol  the upgrade to check for (default: the newest known)
  --list      file with one project on each line; # starts a comment
  --sample    use invented projects, offline

Exit codes:
  0  every project appears ready
  1  at least one project appears not ready
  2  wrong usage, or at least one result is unknown
`

// Source gets the lock file of a project.
type Source interface {
	Get(ctx context.Context, project string) (file string, data []byte, err error)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	source := collector.Collector{HTTP: &http.Client{Timeout: 60 * time.Second}}
	os.Exit(run(ctx, os.Args[1:], source, os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, source Source, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	protocol := flags.Int("protocol", rules.Latest, "protocol number")
	list := flags.String("list", "", "file with projects")
	useSample := flags.Bool("sample", false, "use invented projects")
	asJSON := flags.Bool("json", false, "print JSON")
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}

	projects := flags.Args()
	if *list != "" {
		more, err := readList(*list)
		if err != nil {
			return fail(err)
		}
		projects = append(projects, more...)
	}
	if *useSample == (len(projects) > 0) {
		fmt.Fprint(stderr, usage)
		return 2
	}
	if *useSample {
		projects, source = sample.Projects, sample.Collector{}
	}
	r, err := rules.Load(*protocol)
	if err != nil {
		return fail(err)
	}

	var findings []decider.Finding
	for _, p := range projects {
		findings = append(findings, check(ctx, source, r, p))
	}
	print := report.Text
	if *asJSON {
		print = report.JSON
	}
	if err := print(stdout, r, findings); err != nil {
		return fail(err)
	}
	return exitCode(findings)
}

// check never fails: a problem becomes an unknown result with a reason, so that
// one broken project does not hide the others.
func check(ctx context.Context, source Source, r rules.Rules, project string) decider.Finding {
	f := decider.Finding{Project: project, Result: decider.Unknown}
	file, data, err := source.Get(ctx, project)
	f.File = file
	if err != nil {
		f.Reason = err.Error()
		return f
	}
	var names []string
	for _, s := range r.SDKs {
		names = append(names, s.Name)
	}
	if f.Found, err = lockfile.Versions(file, data, names); err != nil {
		f.Reason = err.Error()
		return f
	}
	f.Result, f.Reason = decider.Decide(r, f.Found)
	return f
}

func readList(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for line := range strings.Lines(string(data)) {
		name, _, _ := strings.Cut(line, "#")
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, errors.New(path + ": no projects found")
	}
	return out, nil
}

// exitCode lets a CI job react. Not ready outranks unknown, because it is the
// more certain answer.
func exitCode(findings []decider.Finding) int {
	code := 0
	for _, f := range findings {
		switch f.Result {
		case decider.NotReady:
			return 1
		case decider.Unknown:
			code = 2
		}
	}
	return code
}
