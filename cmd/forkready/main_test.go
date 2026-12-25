package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/forkready/forkready/internal/collector"
	"github.com/forkready/forkready/internal/decider"
)

func exec(args ...string) (int, string) {
	var out, errOut bytes.Buffer
	code := run(context.Background(), args, collector.Collector{}, &out, &errOut)
	return code, out.String()
}

func TestSampleShowsEveryResult(t *testing.T) {
	code, out := exec("check", "--sample", "--json")
	var got struct{ Findings []decider.Finding }
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	want := []decider.Result{decider.Ready, decider.NotReady, decider.Unknown, decider.Unknown}
	if code != 1 || len(got.Findings) != len(want) {
		t.Fatalf("exit %d, %d findings", code, len(got.Findings))
	}
	for i, f := range got.Findings {
		if f.Result != want[i] {
			t.Errorf("%s = %q, want %q", f.Project, f.Result, want[i])
		}
	}
}

func TestWrongUsage(t *testing.T) {
	for _, args := range [][]string{
		{}, {"nonsense"}, {"check"}, {"check", "--sample", "a/b"}, {"check", "--protocol", "1", "a/b"}, {"check", "--list", "missing.txt"},
	} {
		if code, _ := exec(args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestProjectListIsSortedAndHasNoRepeats(t *testing.T) {
	projects, err := readList("../../projects.txt")
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range projects {
		if strings.Count(p, "/") != 1 {
			t.Errorf("%q is not written as owner/name", p)
		}
		if i > 0 && strings.ToLower(projects[i-1]) >= strings.ToLower(p) {
			t.Errorf("%s must come before %s, and only once", p, projects[i-1])
		}
	}
}
