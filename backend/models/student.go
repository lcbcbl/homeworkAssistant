package models

import (
	"time"

	"gorm.io/gorm"
)

// Student 学生表模型
type Student struct {
	ID            uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	ClassID       uint           `gorm:"not null;index" json:"class_id"`
	Name          string         `gorm:"size:50;not null;index" json:"name"`
	StudentID     string         `gorm:"type:varchar(20);size:20" json:"student_id"`
	Gender        string         `gorm:"size:10" json:"gender"`
	Avatar        string         `gorm:"size:255" json:"avatar"`
	ParentContact string         `gorm:"size:20" json:"parent_contact"`
	Remarks       string         `gorm:"type:text" json:"remarks"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	IsActive      bool           `gorm:"not null;default:true" json:"is_active"`
	DeletedAt     gorm.DeletedAt `json:"-"`
}

// TableName 设置表名
func (Student) TableName() string {
	return "students"
}
