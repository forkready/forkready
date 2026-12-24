package main

import (
	"bytes"
	"context"
	"encoding/json"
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
