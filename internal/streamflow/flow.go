package streamflow

import "live-streaming/internal/streamstate"

type Delayed struct{ Cache *streamstate.Cache }

func (d *Delayed) Submit(value []byte, ready chan<- struct{}, release <-chan struct{}) <-chan []byte {
	snapshot := value
	d.Cache.Save(snapshot)
	out := make(chan []byte, 1)
	go func() { ready <- struct{}{}; <-release; out <- snapshot }()
	return out
}
