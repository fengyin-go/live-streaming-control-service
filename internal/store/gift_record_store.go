package store

import (
	"live-streaming/internal/model"
)

func (s *MemoryStore) CreateGiftRecord(gr *model.GiftRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.giftRecords[gr.ID] = gr
	return nil
}

func (s *MemoryStore) GetGiftRecord(id string) (*model.GiftRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	gr, ok := s.giftRecords[id]
	if !ok {
		return nil, ErrNotFound
	}
	return gr, nil
}

func (s *MemoryStore) ListGiftRecords() []*model.GiftRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.GiftRecord, 0, len(s.giftRecords))
	for _, gr := range s.giftRecords {
		list = append(list, gr)
	}
	return list
}

func (s *MemoryStore) UpdateGiftRecord(gr *model.GiftRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.giftRecords[gr.ID]; !ok {
		return ErrNotFound
	}
	s.giftRecords[gr.ID] = gr
	return nil
}

func (s *MemoryStore) DeleteGiftRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.giftRecords[id]; !ok {
		return ErrNotFound
	}
	delete(s.giftRecords, id)
	return nil
}

func (s *MemoryStore) SumGiftAmountByRoom(roomID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sum := 0
	for _, gr := range s.giftRecords {
		if gr.RoomID == roomID {
			sum += gr.TotalAmount
		}
	}
	return sum
}

func (s *MemoryStore) SumGiftAmountByAnchor(anchorID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sum := 0
	for _, gr := range s.giftRecords {
		if r, ok := s.rooms[gr.RoomID]; ok && r.AnchorID == anchorID {
			sum += gr.TotalAmount
		}
	}
	return sum
}
