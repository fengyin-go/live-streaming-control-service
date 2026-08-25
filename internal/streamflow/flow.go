package streamflow

import "live-streaming/internal/streamstate"

type Recorder struct{ Pool *streamstate.Pool }

func (r *Recorder) Later(value *streamstate.Session, ready chan<- struct{}, release <-chan struct{}) <-chan string {
	out := make(chan string, 1)
	go func() { ready <- struct{}{}; <-release; out <- value.Identity }()
	return out
}
