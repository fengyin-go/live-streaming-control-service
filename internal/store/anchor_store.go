package store

import (
	"live-streaming/internal/model"
)

func (s *MemoryStore) CreateAnchor(a *model.Anchor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.anchors {
		if exist.UserID == a.UserID {
			return ErrConflict
		}
	}
	s.anchors[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAnchor(id string) (*model.Anchor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.anchors[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) GetAnchorByUserID(userID string) (*model.Anchor, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.anchors {
		if a.UserID == userID {
			return a, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListAnchors() []*model.Anchor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Anchor, 0, len(s.anchors))
	for _, a := range s.anchors {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) UpdateAnchor(a *model.Anchor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.anchors[a.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.anchors {
		if exist.ID != a.ID && exist.UserID == a.UserID {
			return ErrConflict
		}
	}
	s.anchors[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteAnchor(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.anchors[id]; !ok {
		return ErrNotFound
	}
	delete(s.anchors, id)
	return nil
}
