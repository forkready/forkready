package collector

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestGetFromGitHub(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/a/npm/HEAD/package-lock.json":
			_, _ = w.Write([]byte("found"))
		case "/a/busy/HEAD/pnpm-lock.yaml":
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer s.Close()
	c := Collector{RawURL: s.URL}

	if name, data, err := c.Get(context.Background(), "a/npm"); name != "package-lock.json" || string(data) != "found" || err != nil {
		t.Errorf("got %s, %q, %v", name, data, err)
	}
	if _, _, err := c.Get(context.Background(), "a/nothing"); !errors.Is(err, ErrNoLockFile) {
		t.Errorf("nothing there: %v", err)
	}
	// Being refused must not look like "this project has no lock file".
	if _, _, err := c.Get(context.Background(), "a/busy"); err == nil || errors.Is(err, ErrNoLockFile) {
		t.Errorf("refused: %v", err)
	}
	for _, bad := range []string{"", "one", "a/b/c", "https://github.com/a/b", "../x"} {
		if _, _, err := c.Get(context.Background(), bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestGetFromFolder(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := (Collector{}).Get(context.Background(), dir); !errors.Is(err, ErrNoLockFile) {
		t.Errorf("empty folder: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if name, _, err := (Collector{}).Get(context.Background(), dir); name != "package-lock.json" || err != nil {
		t.Errorf("got %s, %v", name, err)
	}
}
