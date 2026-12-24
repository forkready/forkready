// Package sample holds invented projects, so that a new contributor can run the
// tool offline and always see the same result.
package sample

import (
	"context"
	"embed"

	"github.com/forkready/forkready/internal/collector"
	"github.com/forkready/forkready/internal/lockfile"
)

//go:embed data
var files embed.FS

// Projects are the invented projects, one for each result.
var Projects = []string{"example-wallet", "example-indexer", "example-exchange", "example-website"}

// Collector reads the invented projects.
type Collector struct{}

// Get works like collector.Collector.Get.
func (Collector) Get(_ context.Context, project string) (string, []byte, error) {
	for _, name := range lockfile.Names {
		if data, err := files.ReadFile("data/" + project + "/" + name); err == nil {
			return name, data, nil
		}
	}
	return "", nil, collector.ErrNoLockFile
}
