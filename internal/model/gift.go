package model

import (
	"strings"
	"time"
)

const (
	GiftTypeNormal   = "normal"
	GiftTypePremium  = "premium"
	GiftTypeAnimated = "animated"
)

type Gift struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IconURL   string    `json:"icon_url"`
	Price     int       `json:"price"`
	Type      string    `json:"type"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (g *Gift) Validate() error {
	g.Name = strings.TrimSpace(g.Name)
	if g.Name == "" {
		return NewValidationError("name", "礼物名称不能为空")
	}
	if g.Price < 0 {
		return NewValidationError("price", "礼物价格不能为负")
	}
	if g.Type == "" {
		g.Type = GiftTypeNormal
	}
	if g.Type != GiftTypeNormal && g.Type != GiftTypePremium && g.Type != GiftTypeAnimated {
		return NewValidationError("type", "礼物类型不合法")
	}
	return nil
}

type GiftFilter struct {
	Type    string
	Enabled *bool
	Keyword string
}

func (f GiftFilter) Match(g *Gift) bool {
	if f.Type != "" && g.Type != f.Type {
		return false
	}
	if f.Enabled != nil && g.Enabled != *f.Enabled {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(g.Name), k) {
			return false
		}
	}
	return true
}
