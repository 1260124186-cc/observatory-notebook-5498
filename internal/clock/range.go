package clock

import "time"

type Range struct {
	From time.Time
	To   time.Time
}

func NewRange(from, to time.Time) Range       { return Range{From: from.UTC(), To: to.UTC()} }
func (r Range) Valid() bool                   { return r.From.Before(r.To) }
func (r Range) Duration() time.Duration       { return r.To.Sub(r.From) }
func (r Range) Contains(value time.Time) bool { return !value.Before(r.From) && value.Before(r.To) }
func (r Range) Expand(delta time.Duration) Range {
	return Range{From: r.From.Add(-delta), To: r.To.Add(delta)}
}
func (r Range) Shift(delta time.Duration) Range {
	return Range{From: r.From.Add(delta), To: r.To.Add(delta)}
}
func (r Range) StartDay() time.Time {
	y, m, d := r.From.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
func (r Range) EndDay() time.Time {
	y, m, d := r.To.Date()
	return time.Date(y, m, d, 23, 59, 59, 0, time.UTC)
}
