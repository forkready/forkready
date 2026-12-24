// Package rules holds what each network upgrade needs. A new upgrade is a new
// JSON file with a link to its source, not a change to the code.
package rules

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/forkready/forkready/internal/version"
)

//go:embed *.json
var files embed.FS

// Rules says which SDK versions Stellar lists for one protocol upgrade.
type Rules struct {
	Protocol    int    `json:"protocol"`
	MainnetDate string `json:"mainnet_date"`
	Source      string `json:"source"`
	SDKs        []SDK  `json:"sdks"`
}

// SDK is the first version of one package that Stellar lists for the protocol,
// on testnet or mainnet. Later versions are often listed too; asking for those
// would call projects unready that already understand the new protocol.
type SDK struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Note    string `json:"note,omitempty"`
}

// Latest is the newest upgrade that has a file here.
const Latest = 30

// Load reads and checks the rules for a protocol.
func Load(protocol int) (Rules, error) {
	data, err := files.ReadFile(fmt.Sprintf("protocol-%d.json", protocol))
	if err != nil {
		return Rules{}, fmt.Errorf("there are no rules for protocol %d", protocol)
	}
	var r Rules
	if err := json.Unmarshal(data, &r); err != nil {
		return Rules{}, fmt.Errorf("protocol-%d.json: %w", protocol, err)
	}
	return r, r.validate(protocol)
}

func (r Rules) validate(protocol int) error {
	var errs []error
	if r.Protocol != protocol {
		errs = append(errs, fmt.Errorf("protocol is %d, expected %d", r.Protocol, protocol))
	}
	if _, err := time.Parse(time.DateOnly, r.MainnetDate); err != nil {
		errs = append(errs, errors.New("mainnet_date must look like 2026-11-23"))
	}
	if u, err := url.Parse(r.Source); err != nil || u.Scheme != "https" {
		errs = append(errs, errors.New("source must be an https link"))
	}
	if len(r.SDKs) == 0 {
		errs = append(errs, errors.New("sdks is empty"))
	}
	for _, s := range r.SDKs {
		if _, err := version.Parse(s.Version); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", s.Name, err))
		}
	}
	return errors.Join(errs...)
}
