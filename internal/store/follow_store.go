package store

import (
	"live-streaming/internal/model"
)

func (s *MemoryStore) CreateFollow(f *model.Follow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.follows {
		if exist.UserID == f.UserID && exist.AnchorID == f.AnchorID {
			return ErrConflict
		}
	}
	s.follows[f.ID] = f
	return nil
}

func (s *MemoryStore) GetFollow(id string) (*model.Follow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.follows[id]
	if !ok {
		return nil, ErrNotFound
	}
	return f, nil
}

func (s *MemoryStore) GetFollowByUserAndAnchor(userID, anchorID string) (*model.Follow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, f := range s.follows {
		if f.UserID == userID && f.AnchorID == anchorID {
			return f, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListFollows() []*model.Follow {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Follow, 0, len(s.follows))
	for _, f := range s.follows {
		list = append(list, f)
	}
	return list
}

func (s *MemoryStore) DeleteFollow(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.follows[id]; !ok {
		return ErrNotFound
	}
	delete(s.follows, id)
	return nil
}

func (s *MemoryStore) CountFollowsByAnchor(anchorID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, f := range s.follows {
		if f.AnchorID == anchorID {
			count++
		}
	}
	return count
}
