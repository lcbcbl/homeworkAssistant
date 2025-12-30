package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户表模型
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string         `gorm:"size:50;not null;uniqueIndex" json:"username"`
	Password  string         `gorm:"size:255;not null" json:"password,omitempty"`
	Name      string         `gorm:"size:50;not null" json:"name"`
	Avatar    string         `gorm:"size:255" json:"avatar"`
	Role      string         `gorm:"size:20;not null;default:'teacher'" json:"role"`
	Phone     string         `gorm:"size:20;uniqueIndex" json:"phone"`
	Email     string         `gorm:"size:100;uniqueIndex" json:"email"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	LastLogin *time.Time     `json:"last_login"`
	IsActive  bool           `gorm:"not null;default:true" json:"is_active"`
	DeletedAt gorm.DeletedAt `json:"-"`
}

// TableName 设置表名
func (User) TableName() string {
	return "users"
}
