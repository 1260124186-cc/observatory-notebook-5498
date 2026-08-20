package httpapi

import (
	"net/url"
	"strconv"
	"strings"
)

type ListQuery struct {
	Status string
	Limit  int
	Target string
	Site   string
}

func ParseListQuery(values url.Values) ListQuery {
	limit := 50
	if raw := values.Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	return ListQuery{Status: strings.TrimSpace(values.Get("status")), Limit: limit, Target: strings.TrimSpace(values.Get("target")), Site: strings.TrimSpace(values.Get("site"))}
}
func IsJSON(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(contentType), "application/json")
}
func TrimPath(path string) string { return strings.Trim(path, "/") }
func PathParts(path string) []string {
	path = TrimPath(path)
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}
func HasParts(path string, n int) bool { return len(PathParts(path)) == n }
func QueryBool(values url.Values, key string) bool {
	value := strings.ToLower(values.Get(key))
	return value == "1" || value == "true" || value == "yes"
}
