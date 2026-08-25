package streamflow

import "live-streaming/internal/streamstate"

type Creator struct{ Builder *streamstate.Builder }

func (c *Creator) Create(id string, fail bool) (value *streamstate.Descriptor, err error) {
	defer func() {
		if recover() != nil {
			value, _ = c.Builder.Get(id)
			err = nil
		}
	}()
	return c.Builder.Build(id, fail), nil
}
