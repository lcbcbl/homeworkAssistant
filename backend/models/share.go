package models

import (
	"time"

	"gorm.io/gorm"
)

// Share 分享表模型
type Share struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	AssignmentID uint           `gorm:"not null;index" json:"assignment_id"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	ShareType    string         `gorm:"size:20;not null" json:"share_type"`
	TargetID     string         `gorm:"size:100" json:"target_id"`
	TargetName   string         `gorm:"size:100" json:"target_name"`
	ShareCode    string         `gorm:"size:50;not null;uniqueIndex" json:"share_code"`
	ShareTime    time.Time      `gorm:"not null" json:"share_time"`
	AccessCount  int            `gorm:"not null;default:0" json:"access_count"`
	ExpiresAt    time.Time      `gorm:"not null;index" json:"expires_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-"`
}

// TableName 设置表名
func (Share) TableName() string {
	return "shares"
}
