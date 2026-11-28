// Device serial masking for non-admins: DEV-1234-XC54 -> DEV-****-XC54 (prefix and suffix kept).

package security

import "strings"

func MaskSerial(serial string) string {
	parts := strings.Split(serial, "-")
	if len(parts) >= 3 {
		for i := 1; i < len(parts)-1; i++ {
			parts[i] = strings.Repeat("*", len([]rune(parts[i])))
		}
		return strings.Join(parts, "-")
	}
	r := []rune(serial)
	const keep = 4
	if len(r) <= keep {
		return strings.Repeat("*", len(r))
	}
	return strings.Repeat("*", len(r)-keep) + string(r[len(r)-keep:])
}
