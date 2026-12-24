// Package lockfile finds which versions of a package a project really installs.
// A lock file says this exactly. package.json does not: ^17.0.0 allows many.
package lockfile

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Names lists the files that can be read, in the order they are looked for.
var Names = []string{"pnpm-lock.yaml", "package-lock.json"}

// Versions returns every installed version of the named packages, sorted and
// without repeats. A project can hold several versions of the same package.
func Versions(file string, data []byte, names []string) (map[string][]string, error) {
	found := map[string][]string{}
	add := func(name, version string) {
		if slices.Contains(names, name) && version != "" && !slices.Contains(found[name], version) {
			found[name] = append(found[name], version)
		}
	}
	var err error
	switch file {
	case "package-lock.json":
		err = npm(data, add)
	case "pnpm-lock.yaml":
		err = pnpm(string(data), add)
	default:
		err = fmt.Errorf("%s is not a lock file that can be read yet", file)
	}
	if err != nil {
		return nil, err
	}
	for _, v := range found {
		slices.Sort(v)
	}
	return found, nil
}

type npmOld struct {
	Version      string            `json:"version"`
	Dependencies map[string]npmOld `json:"dependencies"`
}

func npm(data []byte, add func(name, version string)) error {
	var doc struct {
		LockfileVersion int `json:"lockfileVersion"`
		// Packages is used since npm 7. Keys look like
		// node_modules/a/node_modules/@stellar/stellar-sdk.
		Packages map[string]struct {
			Name    string `json:"name"` // set when a package is installed under another name
			Version string `json:"version"`
		} `json:"packages"`
		Dependencies map[string]npmOld `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("read package-lock.json: %w", err)
	}
	if doc.LockfileVersion == 0 {
		return errors.New("read package-lock.json: it has no lockfileVersion")
	}
	for path, p := range doc.Packages {
		name := p.Name
		if i := strings.LastIndex(path, "node_modules/"); i >= 0 && name == "" {
			name = path[i+len("node_modules/"):]
		}
		add(name, p.Version)
	}
	if len(doc.Packages) == 0 {
		var walk func(map[string]npmOld)
		walk = func(deps map[string]npmOld) {
			for name, d := range deps {
				add(name, d.Version)
				walk(d.Dependencies)
			}
		}
		walk(doc.Dependencies)
	}
	return nil
}

// pnpm reads only the keys of the packages section. Their three known forms are
//
//	'@stellar/stellar-sdk@17.4.0':              (version 9)
//	/@stellar/stellar-sdk@13.0.0(react@18.0.0): (version 6)
//	/@stellar/stellar-sdk/11.0.0_react@17.0.0:  (version 5)
//
// Reading these lines directly avoids a YAML dependency. Any other version of
// the format is refused instead of being guessed at.
func pnpm(text string, add func(name, version string)) error {
	format, section := "", ""
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line[0] != ' ' {
			key, value, _ := strings.Cut(line, ":")
			section = key
			if key == "lockfileVersion" {
				format, _, _ = strings.Cut(strings.Trim(strings.TrimSpace(value), `'"`), ".")
				if format != "9" && format != "6" && format != "5" {
					return fmt.Errorf("read pnpm-lock.yaml: format %q is not supported", format)
				}
			}
			continue
		}
		if section != "packages" || !strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "   ") {
			continue
		}
		key, ok := strings.CutSuffix(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		key = strings.TrimPrefix(strings.Trim(key, `'"`), "/")
		key, _, _ = strings.Cut(key, "(")
		separator := "@"
		if format == "5" {
			separator = "/"
			key, _, _ = strings.Cut(key, "_")
		}
		if i := strings.LastIndex(key, separator); i > 0 {
			add(key[:i], key[i+1:])
		}
	}
	if format == "" {
		return errors.New("read pnpm-lock.yaml: it has no lockfileVersion")
	}
	return nil
}
