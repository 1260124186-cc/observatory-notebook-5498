package catalog

import (
	"strconv"
	"strings"
)

func ParseInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}
func ParseBool(value string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return fallback
	}
}
func JoinNonEmpty(values []string, separator string) string {
	out := []string{}
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return strings.Join(out, separator)
}
func SplitNonEmpty(value, separator string) []string {
	parts := strings.Split(value, separator)
	out := []string{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
func EqualFoldAny(value string, items []string) bool {
	for _, item := range items {
		if strings.EqualFold(value, item) {
			return true
		}
	}
	return false
}
func Prefixes(value string) []string {
	out := []string{}
	for i := 1; i <= len(value); i++ {
		out = append(out, value[:i])
	}
	return out
}
