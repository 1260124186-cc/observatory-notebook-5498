package catalog

type Sequence struct{ items []string }

func NewSequence(values ...string) *Sequence {
	return &Sequence{items: append([]string(nil), values...)}
}
func (s *Sequence) Append(value string) { s.items = append(s.items, value) }
func (s *Sequence) Values() []string    { return append([]string(nil), s.items...) }
func (s *Sequence) First() string {
	if len(s.items) == 0 {
		return ""
	}
	return s.items[0]
}
func (s *Sequence) Last() string {
	if len(s.items) == 0 {
		return ""
	}
	return s.items[len(s.items)-1]
}
func (s *Sequence) Contains(value string) bool {
	for _, item := range s.items {
		if item == value {
			return true
		}
	}
	return false
}
func (s *Sequence) Length() int { return len(s.items) }
func (s *Sequence) Reverse() []string {
	out := make([]string, len(s.items))
	for i, item := range s.items {
		out[len(s.items)-1-i] = item
	}
	return out
}
func (s *Sequence) Unique() []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range s.items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}
