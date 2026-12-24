package rules

import "testing"

func TestEveryKnownProtocolLoads(t *testing.T) {
	entries, err := files.ReadDir(".")
	if err != nil || len(entries) == 0 {
		t.Fatalf("%d files, %v", len(entries), err)
	}
	if _, err := Load(Latest); err != nil {
		t.Errorf("latest: %v", err)
	}
	if _, err := Load(Latest + 1); err == nil {
		t.Error("Latest is not the newest file, or an unknown protocol was accepted")
	}
}

func TestValidate(t *testing.T) {
	good := Rules{30, "2026-11-23", "https://example.org", []SDK{{Name: "a", Version: "1.0.0"}}}
	if err := good.validate(30); err != nil {
		t.Fatal(err)
	}
	for name, r := range map[string]Rules{
		"wrong protocol": {29, good.MainnetDate, good.Source, good.SDKs},
		"bad date":       {30, "soon", good.Source, good.SDKs},
		"no source":      {30, good.MainnetDate, "", good.SDKs},
		"no sdks":        {30, good.MainnetDate, good.Source, nil},
		"bad version":    {30, good.MainnetDate, good.Source, []SDK{{Name: "a", Version: "^1"}}},
	} {
		if r.validate(30) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
