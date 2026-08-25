package service

import (
	"time"

	"live-streaming/internal/model"
)

func (s *Service) BanUser(id string) (*model.User, error) {
	u, err := s.store.GetUser(id)
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatusBanned
	u.UpdatedAt = time.Now()
	if err := s.store.UpdateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) UnbanUser(id string) (*model.User, error) {
	u, err := s.store.GetUser(id)
	if err != nil {
		return nil, err
	}
	u.Status = model.UserStatusActive
	u.UpdatedAt = time.Now()
	if err := s.store.UpdateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) GetUserByNickname(nickname string) (*model.User, error) {
	all := s.store.ListUsers()
	for _, u := range all {
		if u.Nickname == nickname {
			return u, nil
		}
	}
	return nil, model.NewValidationError("nickname", "用户不存在")
}

func (s *Service) BatchBanUsers(ids []string) error {
	for _, id := range ids {
		if _, err := s.BanUser(id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) UpgradeUserLevel(id string) (*model.User, error) {
	u, err := s.store.GetUser(id)
	if err != nil {
		return nil, err
	}
	u.Level++
	u.Exp = 0
	u.UpdatedAt = time.Now()
	if err := s.store.UpdateUser(u); err != nil {
		return nil, err
	}
	return u, nil
}
