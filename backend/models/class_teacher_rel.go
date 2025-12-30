package models

import (
	"time"

	"gorm.io/gorm"
)

// ClassTeacherRel 班级-老师关联表模型
type ClassTeacherRel struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	ClassID   uint           `gorm:"not null;index" json:"class_id"`
	UserID    uint           `gorm:"not null;index" json:"user_id"`
	Subject   string         `gorm:"size:50;not null;index" json:"subject"`
	Role      string         `gorm:"size:20;not null;default:'main'" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

// TableName 设置表名
func (ClassTeacherRel) TableName() string {
	return "class_teacher_rel"
}
