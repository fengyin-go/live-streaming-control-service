package streamflow

import "live-streaming/internal/streamstate"

type Archiver struct{ Manager *streamstate.Manager }

func (a *Archiver) Run(count, failAt int) error {
	for i := 0; i < count; i++ {
		lease, err := a.Manager.Acquire()
		if err != nil {
			return err
		}
		defer lease.Close()
		if i == failAt {
			if err := a.Manager.Finish(streamstate.ErrWrite); err != nil {
				return err
			}
		}
	}
	return a.Manager.Finish(nil)
}
