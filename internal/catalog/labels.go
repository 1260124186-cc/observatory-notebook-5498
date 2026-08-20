package catalog

import (
	"sort"
	"strings"
)

type Label struct {
	Name   string
	Weight int
	Active bool
}

func NormalizeName(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), "-"))
}
func MakeLabel(name string, weight int) Label {
	return Label{Name: NormalizeName(name), Weight: weight, Active: true}
}
func LabelsByWeight(items []Label) []Label {
	out := append([]Label(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Weight == out[j].Weight {
			return out[i].Name < out[j].Name
		}
		return out[i].Weight > out[j].Weight
	})
	return out
}
func ActiveLabels(items []Label) []Label {
	out := []Label{}
	for _, item := range items {
		if item.Active {
			out = append(out, item)
		}
	}
	return out
}
func FindLabel(items []Label, name string) (Label, bool) {
	name = NormalizeName(name)
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return Label{}, false
}
func TotalWeight(items []Label) int {
	n := 0
	for _, item := range items {
		n += item.Weight
	}
	return n
}
func MergeLabels(a, b []Label) []Label {
	out := append([]Label(nil), a...)
	for _, item := range b {
		if _, ok := FindLabel(out, item.Name); !ok {
			out = append(out, item)
		}
	}
	return out
}
func Names(items []Label) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	sort.Strings(out)
	return out
}
func Toggle(items []Label, name string) []Label {
	out := append([]Label(nil), items...)
	for i := range out {
		if out[i].Name == NormalizeName(name) {
			out[i].Active = !out[i].Active
		}
	}
	return out
}
