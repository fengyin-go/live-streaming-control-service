package model

import (
	"strings"
	"time"
)

const (
	AuditResultApproved = "approved"
	AuditResultRejected = "rejected"
)

type AuditLog struct {
	ID        string    `json:"id"`
	DanmakuID string    `json:"danmaku_id"`
	Result    string    `json:"result"`
	Auditor   string    `json:"auditor"`
	HitWord   string    `json:"hit_word"`
	CreatedAt time.Time `json:"created_at"`
}

func (a *AuditLog) Validate() error {
	a.DanmakuID = strings.TrimSpace(a.DanmakuID)
	a.Auditor = strings.TrimSpace(a.Auditor)
	if a.DanmakuID == "" {
		return NewValidationError("danmaku_id", "弹幕 ID 不能为空")
	}
	if a.Result == "" {
		return NewValidationError("result", "审核结果不能为空")
	}
	if a.Result != AuditResultApproved && a.Result != AuditResultRejected {
		return NewValidationError("result", "审核结果不合法")
	}
	if a.Auditor == "" {
		return NewValidationError("auditor", "审核人不能为空")
	}
	return nil
}

type AuditLogFilter struct {
	DanmakuID string
	Result    string
	Auditor   string
}

func (f AuditLogFilter) Match(a *AuditLog) bool {
	if f.DanmakuID != "" && a.DanmakuID != f.DanmakuID {
		return false
	}
	if f.Result != "" && a.Result != f.Result {
		return false
	}
	if f.Auditor != "" && a.Auditor != f.Auditor {
		return false
	}
	return true
}
