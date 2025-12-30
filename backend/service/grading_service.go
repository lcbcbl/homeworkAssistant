package service

import (
	"gorm.io/gorm"

	"homework-assistant/models"
)

// GradingService 作业批改服务
type GradingService struct {
	DB *gorm.DB
}

// NewGradingService 创建作业批改服务实例
func NewGradingService(db *gorm.DB) *GradingService {
	return &GradingService{
		DB: db,
	}
}

// GetAssignmentStudents 获取作业的待批改和已批改学生
func (s *GradingService) GetAssignmentStudents(assignmentID uint) (pendingStudents []models.Student, gradedStudents []models.Score, err error) {
	// 获取作业详情
	var assignment models.Assignment
	if err := s.DB.First(&assignment, assignmentID).Error; err != nil {
		return nil, nil, err
	}

	// 获取已批改学生，按照更新时间倒序排序
	if err := s.DB.Where("assignment_id = ?", assignmentID).Order("updated_at DESC").Find(&gradedStudents).Error; err != nil {
		return nil, nil, err
	}

	// 获取已批改学生ID列表
	var gradedStudentIDs []uint
	for _, score := range gradedStudents {
		gradedStudentIDs = append(gradedStudentIDs, score.StudentID)
	}

	// 获取待批改学生
	query := s.DB.Where("class_id = ?", assignment.ClassID)
	if len(gradedStudentIDs) > 0 {
		query = query.Where("id NOT IN ?", gradedStudentIDs)
	}
	if err := query.Find(&pendingStudents).Error; err != nil {
		return nil, nil, err
	}

	return pendingStudents, gradedStudents, nil
}

// GetAssignmentDetail 获取作业详情
func (s *GradingService) GetAssignmentDetail(assignmentID uint) (models.Assignment, error) {
	var assignment models.Assignment
	if err := s.DB.First(&assignment, assignmentID).Error; err != nil {
		return models.Assignment{}, err
	}
	return assignment, nil
}

// GetPendingStudents 获取待批改学生列表
func (s *GradingService) GetPendingStudents(assignmentID uint) ([]models.Student, error) {
	// 获取作业详情
	var assignment models.Assignment
	if err := s.DB.First(&assignment, assignmentID).Error; err != nil {
		return nil, err
	}

	// 获取已批改学生ID列表
	var gradedStudentIDs []uint
	if err := s.DB.Model(&models.Score{}).Where("assignment_id = ?", assignmentID).Pluck("student_id", &gradedStudentIDs).Error; err != nil {
		return nil, err
	}

	// 获取待批改学生
	var pendingStudents []models.Student
	query := s.DB.Where("class_id = ?", assignment.ClassID)
	if len(gradedStudentIDs) > 0 {
		query = query.Where("id NOT IN ?", gradedStudentIDs)
	}
	if err := query.Find(&pendingStudents).Error; err != nil {
		return nil, err
	}

	return pendingStudents, nil
}

// 获取已批改学生列表，按照更新时间倒序排序
func (s *GradingService) GetGradedStudents(assignmentID uint) ([]models.Score, error) {
	var scores []models.Score
	if err := s.DB.Where("assignment_id = ?", assignmentID).Order("updated_at DESC").Find(&scores).Error; err != nil {
		return nil, err
	}
	return scores, nil
}
