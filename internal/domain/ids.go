package domain

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

func StableID(prefix, seed string, now time.Time) string {
	h := sha1.Sum([]byte(prefix + "|" + seed + "|" + now.UTC().Format(time.RFC3339Nano)))
	return fmt.Sprintf("%s-%s", prefix, hex.EncodeToString(h[:6]))
}
func SafeName(value string) string  { return strings.Trim(strings.ToLower(value), " -_") }
func CopyIDs(ids []string) []string { return append([]string(nil), ids...) }
func SameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
