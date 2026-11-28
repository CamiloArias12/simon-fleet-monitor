// Tests for device serial masking.

package security

import (
	"testing"

	"simon-fleet-api/pkg/security"
)

func TestMaskSerial(t *testing.T) {
	cases := map[string]string{
		"DEV-1234-XC54":  "DEV-****-XC54",
		"DEV-12-34-XC54": "DEV-**-**-XC54",
		"DEV-XC54":       "****XC54",
		"ABCDEFGH":       "****EFGH",
		"ABC":            "***",
		"":               "",
	}
	for in, want := range cases {
		if got := security.MaskSerial(in); got != want {
			t.Errorf("MaskSerial(%q) = %q, want %q", in, got, want)
		}
	}
}
