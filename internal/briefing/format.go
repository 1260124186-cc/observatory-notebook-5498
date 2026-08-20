package briefing

import (
	"example.com/observatory-notebook/internal/domain"
	"fmt"
	"sort"
	"strings"
)

func Format(b domain.Briefing) string {
	keys := make([]string, 0, len(b.TagCounts))
	for k := range b.TagCounts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{}
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, b.TagCounts[k]))
	}
	return fmt.Sprintf("%d observations [%s]", len(b.ObservationIDs), strings.Join(parts, ", "))
}
func HasTag(b domain.Briefing, tag string) bool { _, ok := b.TagCounts[tag]; return ok }
func TotalTags(b domain.Briefing) int {
	n := 0
	for _, v := range b.TagCounts {
		n += v
	}
	return n
}
func CopyBriefing(b domain.Briefing) domain.Briefing {
	b.ObservationIDs = domain.CopyIDs(b.ObservationIDs)
	b.TagCounts = map[string]int{}
	for k, v := range b.TagCounts {
		b.TagCounts[k] = v
	}
	return b
}

func SummaryTopTag(counts map[string]int) string { return TopTag(counts) }
func SummaryHasTags(counts map[string]int) bool  { return len(counts) > 0 }
func SummaryTagCount(counts map[string]int) int  { return len(counts) }
