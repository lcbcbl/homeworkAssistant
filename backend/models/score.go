package models

import (
	"time"

	"gorm.io/gorm"
)

// Score 成绩表模型
type Score struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	AssignmentID uint           `gorm:"not null;uniqueIndex:idx_assignment_student" json:"assignment_id"`
	StudentID    uint           `gorm:"not null;uniqueIndex:idx_assignment_student" json:"student_id"`
	Student      Student        `gorm:"foreignKey:StudentID" json:"student"`
	Score        *float64       `gorm:"type:decimal(5,2)" json:"score"`
	Grade        string         `gorm:"size:10" json:"grade"`
	Comments     string         `gorm:"type:text" json:"comments"`
	GradedAt     time.Time      `json:"graded_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-"`
}

// TableName 设置表名
func (Score) TableName() string {
	return "scores"
}
