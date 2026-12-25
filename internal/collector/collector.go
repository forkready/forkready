// Package collector gets the lock file of a project from a folder or from a
// public GitHub repository. It needs no key and changes nothing.
package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/forkready/forkready/internal/lockfile"
)

// ErrNoLockFile means that none of the known lock files was found.
var ErrNoLockFile = errors.New("no lock file that can be read was found in the main folder (" + strings.Join(lockfile.Names, ", ") + ")")

const maxFile = 50 << 20

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)

// Collector reads projects. The zero value uses GitHub.
type Collector struct {
	RawURL string // for tests
	HTTP   *http.Client
}

// Get returns the name and content of the project's lock file. An existing
// folder is read from disk; anything else must look like owner/name.
func (c Collector) Get(ctx context.Context, project string) (string, []byte, error) {
	if info, err := os.Stat(project); err == nil && info.IsDir() {
		for _, name := range lockfile.Names {
			data, err := os.ReadFile(filepath.Join(project, name))
			if !errors.Is(err, os.ErrNotExist) {
				return name, data, err
			}
		}
		return "", nil, ErrNoLockFile
	}
	if !repoPattern.MatchString(project) {
		return "", nil, fmt.Errorf("%q is neither a folder nor a GitHub repository written as owner/name", project)
	}
	for _, name := range lockfile.Names {
		data, found, err := c.fetch(ctx, project, name)
		if err != nil || found {
			return name, data, err
		}
	}
	return "", nil, ErrNoLockFile
}

func (c Collector) fetch(ctx context.Context, repo, name string) ([]byte, bool, error) {
	base := c.RawURL
	if base == "" {
		base = "https://raw.githubusercontent.com"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+repo+"/HEAD/"+name, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", "forkready (+https://github.com/forkready/forkready)")
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, false, nil
	default:
		return nil, false, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFile+1))
	if err == nil && len(data) > maxFile {
		err = errors.New("the lock file is larger than 50 MB")
	}
	return data, true, err
}
