// Tests for device key generation and hashing.

package security

import (
	"strings"
	"testing"

	"simon-fleet-api/pkg/security"
)

func TestGenerateDeviceKey(t *testing.T) {
	plain, hash, err := security.GenerateDeviceKey()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plain, security.DeviceKeyPrefix) {
		t.Fatalf("key %q must start with %q", plain, security.DeviceKeyPrefix)
	}
	if got := len(plain) - len(security.DeviceKeyPrefix); got != 64 {
		t.Fatalf("random part must be 64 hex chars, got %d", got)
	}
	if len(hash) != 64 {
		t.Fatalf("hash must fit char(64), got %d chars", len(hash))
	}
	if hash != security.HashDeviceKey(plain) {
		t.Fatal("returned hash must match HashDeviceKey(plain)")
	}
	if strings.Contains(hash, plain) {
		t.Fatal("hash must not contain the plain key")
	}
}

func TestGenerateDeviceKeyIsUnique(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		plain, _, err := security.GenerateDeviceKey()
		if err != nil {
			t.Fatal(err)
		}
		if seen[plain] {
			t.Fatal("duplicate device key generated")
		}
		seen[plain] = true
	}
}

func TestHashDeviceKeyIsDeterministic(t *testing.T) {
	first, second := security.HashDeviceKey("dk_abc"), security.HashDeviceKey("dk_abc")
	if first != second {
		t.Fatal("same key must produce the same hash")
	}
	if security.HashDeviceKey("dk_abc") == security.HashDeviceKey("dk_abd") {
		t.Fatal("different keys must produce different hashes")
	}
}
