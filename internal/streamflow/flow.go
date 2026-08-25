package streamflow

import (
	"context"
	"live-streaming/internal/streamstate"
)

type Manager struct{ Scheduler *streamstate.Scheduler }

func (m *Manager) Run(ctx context.Context) { m.Scheduler.Start(context.Background()) }
func (m *Manager) Shutdown(ctx context.Context) error {
	select {
	case <-m.Scheduler.Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
