package catalog

import (
	"sort"
	"strings"
)

type Group struct {
	Key     string
	Members []string
}

func NewGroup(key string) Group { return Group{Key: strings.TrimSpace(key), Members: []string{}} }
func (g Group) Add(member string) Group {
	member = strings.TrimSpace(member)
	if member == "" {
		return g
	}
	for _, v := range g.Members {
		if v == member {
			return g
		}
	}
	g.Members = append(g.Members, member)
	return g
}
func (g Group) Has(member string) bool {
	member = strings.TrimSpace(member)
	for _, v := range g.Members {
		if v == member {
			return true
		}
	}
	return false
}
func (g Group) Sorted() Group {
	out := Group{Key: g.Key, Members: append([]string(nil), g.Members...)}
	sort.Strings(out.Members)
	return out
}
func (g Group) Size() int   { return len(g.Members) }
func (g Group) Empty() bool { return len(g.Members) == 0 }
func MergeGroups(a, b Group) Group {
	out := Group{Key: a.Key, Members: append([]string(nil), a.Members...)}
	for _, v := range b.Members {
		out = out.Add(v)
	}
	return out
}
func GroupsBySize(items []Group) []Group {
	out := append([]Group(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Size() > out[j].Size() })
	return out
}
func FindGroup(items []Group, key string) (Group, bool) {
	for _, item := range items {
		if item.Key == key {
			return item, true
		}
	}
	return Group{}, false
}
