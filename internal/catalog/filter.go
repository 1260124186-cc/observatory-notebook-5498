package catalog

import "strings"

type Filter struct {
	Prefix   string
	Contains string
	Minimum  int
}

func NewFilter() Filter                           { return Filter{} }
func (f Filter) WithPrefix(value string) Filter   { f.Prefix = value; return f }
func (f Filter) WithContains(value string) Filter { f.Contains = value; return f }
func (f Filter) WithMinimum(value int) Filter     { f.Minimum = value; return f }
func (f Filter) Match(value string) bool {
	if f.Prefix != "" && !strings.HasPrefix(value, f.Prefix) {
		return false
	}
	if f.Contains != "" && !strings.Contains(value, f.Contains) {
		return false
	}
	return len(value) >= f.Minimum
}
func (f Filter) Apply(values []string) []string {
	out := []string{}
	for _, value := range values {
		if f.Match(value) {
			out = append(out, value)
		}
	}
	return out
}
func (f Filter) Empty() bool      { return f.Prefix == "" && f.Contains == "" && f.Minimum == 0 }
func (f Filter) Describe() string { return f.Prefix + "|" + f.Contains }
