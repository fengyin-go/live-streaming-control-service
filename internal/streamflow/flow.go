package streamflow

import "live-streaming/internal/streamstate"

type Publisher struct{ Events []string }
type Service struct {
	Store     *streamstate.Store
	Publisher *Publisher
}

func (s *Service) Commit(value string) error {
	s.Publisher.Events = append(s.Publisher.Events, value)
	return s.Store.Save(value)
}
