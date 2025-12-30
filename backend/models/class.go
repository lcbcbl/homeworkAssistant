package models

import (
	"time"

	"gorm.io/gorm"
)

// Class 班级表模型
type Class struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string         `gorm:"size:50;not null;index" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	IsActive    bool           `gorm:"not null;default:true" json:"is_active"`
	DeletedAt   gorm.DeletedAt `json:"-"`
}

// TableName 设置表名
func (Class) TableName() string {
	return "classes"
}
