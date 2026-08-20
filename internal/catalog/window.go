package catalog

import "time"

type Window struct {
	Start time.Time
	End   time.Time
}

func NewWindow(start, end time.Time) Window    { return Window{Start: start.UTC(), End: end.UTC()} }
func (w Window) Valid() bool                   { return w.Start.Before(w.End) }
func (w Window) Contains(value time.Time) bool { return !value.Before(w.Start) && value.Before(w.End) }
func (w Window) Duration() time.Duration       { return w.End.Sub(w.Start) }
func (w Window) Days() int                     { return int(w.Duration().Hours() / 24) }
func (w Window) Shift(delta time.Duration) Window {
	return Window{Start: w.Start.Add(delta), End: w.End.Add(delta)}
}
func (w Window) Expand(delta time.Duration) Window {
	return Window{Start: w.Start.Add(-delta), End: w.End.Add(delta)}
}
func (w Window) Intersect(other Window) (Window, bool) {
	start := w.Start
	if other.Start.After(start) {
		start = other.Start
	}
	end := w.End
	if other.End.Before(end) {
		end = other.End
	}
	if !start.Before(end) {
		return Window{}, false
	}
	return NewWindow(start, end), true
}
