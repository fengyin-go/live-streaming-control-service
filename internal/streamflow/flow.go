package streamflow

import "live-streaming/internal/streamstate"

type Reconnector struct{ Tracker *streamstate.Tracker }

func (r *Reconnector) FirstFailed(operation string) {
	r.Tracker.Effect(operation)
	r.Tracker.Apply(1, "retrying")
}
func (r *Reconnector) RetrySucceeded(operation string) {
	r.Tracker.Effect(operation + "-retry")
	r.Tracker.Apply(2, "connected")
}
func (r *Reconnector) LateFirstCallback() { r.Tracker.Apply(1, "retrying") }
