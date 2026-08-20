package catalog

import "strings"

type Index struct{ values map[string][]string }

func NewIndex() *Index { return &Index{values: map[string][]string{}} }
func (i *Index) Put(key, value string) {
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if key == "" || value == "" {
		return
	}
	for _, v := range i.values[key] {
		if v == value {
			return
		}
	}
	i.values[key] = append(i.values[key], value)
}
func (i *Index) Get(key string) []string { return append([]string(nil), i.values[key]...) }
func (i *Index) Has(key, value string) bool {
	for _, v := range i.values[key] {
		if v == value {
			return true
		}
	}
	return false
}
func (i *Index) Delete(key, value string) {
	items := i.values[key]
	out := items[:0]
	for _, v := range items {
		if v != value {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		delete(i.values, key)
	} else {
		i.values[key] = out
	}
}
func (i *Index) Keys() []string {
	out := []string{}
	for k := range i.values {
		out = append(out, k)
	}
	return out
}
func (i *Index) Count(key string) int { return len(i.values[key]) }
func (i *Index) Clear()               { i.values = map[string][]string{} }
