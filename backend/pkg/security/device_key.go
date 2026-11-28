// Device keys: 32 random bytes (256 bits), so a fast SHA-256 is enough to store them;
// the plain key is shown once and only the hash is kept.

package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

const DeviceKeyPrefix = "dk_"

const deviceKeyBytes = 32

func GenerateDeviceKey() (plain, hash string, err error) {
	b := make([]byte, deviceKeyBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	plain = DeviceKeyPrefix + hex.EncodeToString(b)
	return plain, HashDeviceKey(plain), nil
}

func HashDeviceKey(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
