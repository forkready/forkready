package lockfile

import (
	"slices"
	"testing"
)

const sdk = "@stellar/stellar-sdk"

func TestVersions(t *testing.T) {
	for _, tt := range []struct {
		name, file, data string
		want             []string
	}{
		{"npm 7 and newer", "package-lock.json", `{"lockfileVersion":3,"packages":{"":{"version":"1.0.0"},
			"node_modules/@stellar/stellar-sdk":{"version":"17.4.0"},
			"node_modules/kit/node_modules/@stellar/stellar-sdk":{"version":"13.0.0"},
			"node_modules/other/node_modules/@stellar/stellar-sdk":{"version":"13.0.0"}}}`, []string{"13.0.0", "17.4.0"}},
		{"npm 6", "package-lock.json", `{"lockfileVersion":1,"dependencies":{"kit":{"version":"1.0.0",
			"dependencies":{"@stellar/stellar-sdk":{"version":"11.0.0"}}}}}`, []string{"11.0.0"}},
		{"installed under another name", "package-lock.json", `{"lockfileVersion":3,"packages":{
			"node_modules/sdk":{"name":"@stellar/stellar-sdk","version":"17.4.0"}}}`, []string{"17.4.0"}},
		{"similar names do not count", "package-lock.json", `{"lockfileVersion":3,"packages":{
			"node_modules/@stellar/stellar-sdk-extra":{"version":"1.0.0"}}}`, nil},
		{"pnpm 9", "pnpm-lock.yaml", "lockfileVersion: '9.0'\npackages:\n\n  '@stellar/stellar-sdk@17.4.0':\n    resolution: {}\nsnapshots:\n  '@stellar/stellar-sdk@17.4.0(x@1.0.0)': {}\n", []string{"17.4.0"}},
		{"pnpm 8", "pnpm-lock.yaml", "lockfileVersion: '6.0'\npackages:\n  /@stellar/stellar-sdk@13.0.0(react@18.0.0):\n    dev: false\n", []string{"13.0.0"}},
		{"pnpm 7", "pnpm-lock.yaml", "lockfileVersion: 5.4\npackages:\n  /@stellar/stellar-sdk/11.0.0_react@17.0.0:\n    dev: false\n", []string{"11.0.0"}},
		{"pnpm with Windows line ends", "pnpm-lock.yaml", "lockfileVersion: '9.0'\r\npackages:\r\n  '@stellar/stellar-sdk@17.4.0':\r\n", []string{"17.4.0"}},
		{"a warning that names the package", "pnpm-lock.yaml", "lockfileVersion: '9.0'\npackages:\n  'old@1.0.0':\n    deprecated: 'use @stellar/stellar-sdk@17.4.0:'\n", nil},
		{"yarn 1", "yarn.lock", "# yarn lockfile v1\n\n\"@stellar/stellar-sdk@^13.0.0\", \"@stellar/stellar-sdk@^13.1.0\":\n  version \"13.3.0\"\n  dependencies:\n    version \"1.0.0\"\n\n\"@stellar/stellar-sdk@17.4.0\":\n  version \"17.4.0\"\n", []string{"13.3.0", "17.4.0"}},
		{"yarn 1, under another name", "yarn.lock", "# yarn lockfile v1\n\"sdk@npm:@stellar/stellar-sdk@^17.0.0\":\n  version \"17.4.0\"\n", []string{"17.4.0"}},
		{"yarn 1, another package under this name", "yarn.lock", "# yarn lockfile v1\n\"@stellar/stellar-sdk@npm:left-pad@^1.0.0\":\n  version \"1.3.0\"\n", nil},
		{"yarn 1, Windows line ends", "yarn.lock", "# yarn lockfile v1\r\n\"@stellar/stellar-sdk@^17.0.0\":\r\n  version \"17.4.0\"\r\n", []string{"17.4.0"}},
		{"yarn 2 and newer", "yarn.lock", "__metadata:\n  version: 8\n\n\"@stellar/stellar-sdk@npm:^17.0.0\":\n  version: 17.4.0\n  resolution: \"@stellar/stellar-sdk@npm:17.4.0\"\n  dependencies:\n    \"@stellar/stellar-sdk\": \"npm:^1.0.0\"\n\n\"@stellar/stellar-sdk@npm:13.0.0\":\n  version: 13.0.0\n  resolution: \"@stellar/stellar-sdk@npm:13.0.0\"\n", []string{"13.0.0", "17.4.0"}},
		{"yarn 2, under another name", "yarn.lock", "__metadata:\n  version: 8\n\"sdk@npm:@stellar/stellar-sdk@^17.0.0\":\n  version: 17.4.0\n  resolution: \"@stellar/stellar-sdk@npm:17.4.0\"\n", []string{"17.4.0"}},
		{"yarn 2, the project itself", "yarn.lock", "__metadata:\n  version: 8\n\"@stellar/stellar-sdk@workspace:.\":\n  version: 0.0.0-use.local\n  resolution: \"@stellar/stellar-sdk@workspace:.\"\n", nil},
	} {
		got, err := Versions(tt.file, []byte(tt.data), []string{sdk})
		if err != nil || !slices.Equal(got[sdk], tt.want) {
			t.Errorf("%s: got %v, %v", tt.name, got, err)
		}
	}
}

func TestVersionsRefusesWhatItCannotRead(t *testing.T) {
	for name, in := range map[string][2]string{
		"broken json":        {"package-lock.json", `{`},
		"not a lock file":    {"package-lock.json", `{"name":"x"}`},
		"empty pnpm":         {"pnpm-lock.yaml", ""},
		"future pnpm format": {"pnpm-lock.yaml", "lockfileVersion: '12.0'\n"},
		"empty yarn":         {"yarn.lock", ""},
		"future yarn 1":      {"yarn.lock", "# yarn lockfile v2\n"},
		"another format":     {"yarn.lock", "lockfileVersion: '9.0'\n"},
		"unknown lock file":  {"bun.lock", "{}"},
	} {
		if got, err := Versions(in[0], []byte(in[1]), []string{sdk}); err == nil {
			t.Errorf("%s was read as %v", name, got)
		}
	}
}
