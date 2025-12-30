package models

import (
	"time"

	"gorm.io/gorm"
)

// Assignment 作业表模型
type Assignment struct {
	ID          uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	ClassID     uint             `gorm:"not null;index" json:"class_id"`
	Title       string           `gorm:"size:100;not null;index" json:"title"`
	Description string           `gorm:"type:text" json:"description"`
	Type        AssignmentType   `gorm:"size:20;not null;default:'homework'" json:"type"`
	ScoreType   ScoreType        `gorm:"size:20;not null;default:'percentage'" json:"score_type"`
	FullScore   float64          `gorm:"type:decimal(5,2);not null;default:100.00" json:"full_score"`
	GradeConfig string           `gorm:"type:text" json:"grade_config"`
	DueDate     *time.Time       `gorm:"index" json:"due_date"`
	Status      AssignmentStatus  `gorm:"size:20;not null;default:'grading';index" json:"status"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	DeletedAt   gorm.DeletedAt   `json:"-"`
}

// TableName 设置表名
func (Assignment) TableName() string {
	return "assignments"
}
