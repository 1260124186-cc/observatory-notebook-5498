package catalog

import "strings"

type Report struct {
	Labels int
	Groups int
	Active int
	Weight int
}

func BuildReport(c *Catalog) Report {
	if c == nil {
		return Report{}
	}
	r := Report{Labels: len(c.Items), Groups: len(c.Groups)}
	for _, item := range c.Items {
		if item.Active {
			r.Active++
		}
		r.Weight += item.Weight
	}
	return r
}

func (r Report) Total() int { return r.Labels + r.Groups }
func (r Report) ActiveRatio() float64 {
	if r.Labels == 0 {
		return 0
	}
	return float64(r.Active) / float64(r.Labels)
}
func (r Report) Weighted() bool { return r.Weight > 0 }
func (r Report) Balanced() bool { return r.Groups > 0 && r.Active > 0 }
func (r Report) Empty() bool    { return r.Labels == 0 && r.Groups == 0 }
func (r Report) Summary() string {
	return strings.Join([]string{
		"labels=" + formatNumber(r.Labels),
		"groups=" + formatNumber(r.Groups),
		"active=" + formatNumber(r.Active),
	}, ",")
}

func formatNumber(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	chars := []byte{}
	for value > 0 {
		chars = append([]byte{byte('0' + value%10)}, chars...)
		value /= 10
	}
	if negative {
		chars = append([]byte{'-'}, chars...)
	}
	return string(chars)
}

func CombineReports(a, b Report) Report {
	return Report{Labels: a.Labels + b.Labels, Groups: a.Groups + b.Groups, Active: a.Active + b.Active, Weight: a.Weight + b.Weight}
}
func (r Report) Difference(other Report) Report {
	return Report{Labels: r.Labels - other.Labels, Groups: r.Groups - other.Groups, Active: r.Active - other.Active, Weight: r.Weight - other.Weight}
}
func (r Report) AtLeast(labels, groups int) bool { return r.Labels >= labels && r.Groups >= groups }
func (r Report) HasInactive() bool               { return r.Active < r.Labels }
func (r Report) WeightPerLabel() float64 {
	if r.Labels == 0 {
		return 0
	}
	return float64(r.Weight) / float64(r.Labels)
}
func (r Report) WeightPerActive() float64 {
	if r.Active == 0 {
		return 0
	}
	return float64(r.Weight) / float64(r.Active)
}
func (r Report) SameShape(other Report) bool {
	return r.Labels == other.Labels && r.Groups == other.Groups
}
func (r Report) MoreActiveThan(other Report) bool   { return r.Active > other.Active }
func (r Report) MoreWeightedThan(other Report) bool { return r.Weight > other.Weight }
func (r Report) Normalize() Report {
	if r.Labels < 0 {
		r.Labels = 0
	}
	if r.Groups < 0 {
		r.Groups = 0
	}
	if r.Active < 0 {
		r.Active = 0
	}
	if r.Active > r.Labels {
		r.Active = r.Labels
	}
	if r.Weight < 0 {
		r.Weight = 0
	}
	return r
}
func (r Report) Valid() bool { return r.Normalize() == r }
func ReportNames(items []Report) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Summary())
	}
	return out
}

func (r Report) LabelDensity() float64 {
	if r.Total() == 0 {
		return 0
	}
	return float64(r.Labels) / float64(r.Total())
}
func (r Report) GroupDensity() float64 {
	if r.Total() == 0 {
		return 0
	}
	return float64(r.Groups) / float64(r.Total())
}
func (r Report) NeedsLabels(minimum int) bool { return r.Labels < minimum }
func (r Report) NeedsGroups(minimum int) bool { return r.Groups < minimum }
func (r Report) ActiveCount() int             { return r.Active }
func (r Report) InactiveCount() int           { return r.Labels - r.Active }
func (r Report) WeightCount() int             { return r.Weight }
func (r Report) WithActive(value int) Report  { r.Active = value; return r.Normalize() }
func (r Report) WithWeight(value int) Report  { r.Weight = value; return r.Normalize() }
func (r Report) WithGroups(value int) Report  { r.Groups = value; return r.Normalize() }
func (r Report) WithLabels(value int) Report  { r.Labels = value; return r.Normalize() }
func (r Report) AddLabel(active bool, weight int) Report {
	r.Labels++
	if active {
		r.Active++
	}
	r.Weight += weight
	return r.Normalize()
}
func (r Report) AddGroup() Report { r.Groups++; return r }
func (r Report) RemoveGroup() Report {
	if r.Groups > 0 {
		r.Groups--
	}
	return r
}
func (r Report) RemoveLabel() Report {
	if r.Labels > 0 {
		r.Labels--
		if r.Active > r.Labels {
			r.Active = r.Labels
		}
	}
	return r
}
func (r Report) Compare(other Report) int {
	if r.Total() < other.Total() {
		return -1
	}
	if r.Total() > other.Total() {
		return 1
	}
	return 0
}
func (r Report) CompareWeight(other Report) int {
	if r.Weight < other.Weight {
		return -1
	}
	if r.Weight > other.Weight {
		return 1
	}
	return 0
}
func (r Report) Description() string {
	if r.Empty() {
		return "empty"
	}
	if r.Balanced() {
		return "balanced"
	}
	return "partial"
}
