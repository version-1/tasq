package codex

import (
	"encoding/json"
	"testing"
)

func TestVerifyCLI(t *testing.T) {
	for version, want := range map[string]bool{
		"0.178.999": false, "0.179.0-rc.1": false, "0.179.0": true,
		"0.179.0+build.2": true, "0.180.0": true, "0.180.0-beta.1": true,
		"0.99.0": false, "0.1000.0": true, "1.0.0": true,
		"0.180": false, "1": false, "0.0180.0": false, "v0.180.0": false,
		"0.180.0-01": false, "": false,
	} {
		raw, _ := json.Marshal(version)
		if err := verifyCLI(raw); (err == nil) != want {
			t.Errorf("%q: want accepted=%t, err=%v", version, want, err)
		}
	}
}
