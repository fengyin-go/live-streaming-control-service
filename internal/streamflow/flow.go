package streamflow

import "live-streaming/internal/streamstate"

type Observer struct{ Registry *streamstate.Registry }

func (o *Observer) Later(key string, ready chan<- struct{}, release <-chan struct{}) <-chan streamstate.Member {
	out := make(chan streamstate.Member, 1)
	go func() { ready <- struct{}{}; <-release; out <- *o.Registry.Snapshot(key) }()
	return out
}
