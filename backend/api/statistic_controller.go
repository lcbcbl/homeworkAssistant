package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework-assistant/models"
)

// StatisticController 统计控制器
type StatisticController struct {
	BaseController
}

// NewStatisticController 创建统计控制器实例
func NewStatisticController(db *gorm.DB) *StatisticController {
	return &StatisticController{
		BaseController: NewBaseController(db),
	}
}

// GetClassStatistics 获取班级统计数据
func (c *StatisticController) GetClassStatistics(ctx *gin.Context) {
	// 获取班级ID
	classIDStr := ctx.Param("classId")
	classID, err := strconv.ParseUint(classIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的班级ID", err.Error())
		return
	}

	// 计算班级平均分
	var avgScore float64
	if err := c.DB.Model(&models.Score{}).
		Joins("JOIN assignments a ON scores.assignment_id = a.id").
		Where("a.class_id = ? AND scores.score IS NOT NULL", classID).
		Select("AVG(scores.score)").
		Scan(&avgScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取班级平均分失败", err.Error())
		return
	}

	// 计算班级完成率
	var totalAssignments int64
	var completedAssignments int64

	if err := c.DB.Model(&models.Assignment{}).
		Where("class_id = ?", classID).
		Count(&totalAssignments).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取作业总数失败", err.Error())
		return
	}

	if err := c.DB.Model(&models.Assignment{}).
		Where("class_id = ? AND status = ?", classID, "completed").
		Count(&completedAssignments).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取完成作业数失败", err.Error())
		return
	}

	completionRate := 0.0
	if totalAssignments > 0 {
		completionRate = float64(completedAssignments) / float64(totalAssignments) * 100
	}

	// 计算最高分和最低分
	var highestScore float64
	var lowestScore float64

	if err := c.DB.Model(&models.Score{}).
		Joins("JOIN assignments a ON scores.assignment_id = a.id").
		Where("a.class_id = ? AND scores.score IS NOT NULL", classID).
		Select("MAX(scores.score)").
		Scan(&highestScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取最高分失败", err.Error())
		return
	}

	if err := c.DB.Model(&models.Score{}).
		Joins("JOIN assignments a ON scores.assignment_id = a.id").
		Where("a.class_id = ? AND scores.score IS NOT NULL", classID).
		Select("MIN(scores.score)").
		Scan(&lowestScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取最低分失败", err.Error())
		return
	}

	// 构建响应
	resp := map[string]interface{}{
		"average_score":    avgScore,
		"completion_rate":  completionRate,
		"highest_score":    highestScore,
		"lowest_score":     lowestScore,
		"total_assignments": totalAssignments,
	}

	c.SuccessResponse(ctx, resp)
}

// GetStudentStatistics 获取学生统计数据
func (c *StatisticController) GetStudentStatistics(ctx *gin.Context) {
	// 获取学生ID
	studentIDStr := ctx.Param("studentId")
	studentID, err := strconv.ParseUint(studentIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的学生ID", err.Error())
		return
	}

	// 计算学生平均分
	var avgScore float64
	if err := c.DB.Model(&models.Score{}).
		Where("student_id = ? AND score IS NOT NULL", studentID).
		Select("AVG(score)").
		Scan(&avgScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取学生平均分失败", err.Error())
		return
	}

	// 计算学生作业完成数
	var totalAssignments int64
	var completedAssignments int64

	if err := c.DB.Model(&models.Assignment{}).
		Joins("JOIN students s ON assignments.class_id = s.class_id").
		Where("s.id = ?", studentID).
		Count(&totalAssignments).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取作业总数失败", err.Error())
		return
	}

	if err := c.DB.Model(&models.Score{}).
		Where("student_id = ? AND score IS NOT NULL", studentID).
		Count(&completedAssignments).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取完成作业数失败", err.Error())
		return
	}

	// 计算学生完成率
	completionRate := 0.0
	if totalAssignments > 0 {
		completionRate = float64(completedAssignments) / float64(totalAssignments) * 100
	}

	// 计算最高分和最低分
	var highestScore float64
	var lowestScore float64

	if err := c.DB.Model(&models.Score{}).
		Where("student_id = ? AND score IS NOT NULL", studentID).
		Select("MAX(score)").
		Scan(&highestScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取最高分失败", err.Error())
		return
	}

	if err := c.DB.Model(&models.Score{}).
		Where("student_id = ? AND score IS NOT NULL", studentID).
		Select("MIN(score)").
		Scan(&lowestScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取最低分失败", err.Error())
		return
	}

	// 构建响应
	resp := map[string]interface{}{
		"average_score":    avgScore,
		"completion_rate":  completionRate,
		"highest_score":    highestScore,
		"lowest_score":     lowestScore,
		"total_assignments": totalAssignments,
	}

	c.SuccessResponse(ctx, resp)
}

// GetAssignmentStatistics 获取作业统计数据
func (c *StatisticController) GetAssignmentStatistics(ctx *gin.Context) {
	// 获取作业ID
	assignmentIDStr := ctx.Param("assignmentId")
	assignmentID, err := strconv.ParseUint(assignmentIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 计算作业平均分
	var avgScore float64
	if err := c.DB.Model(&models.Score{}).
		Where("assignment_id = ? AND score IS NOT NULL", assignmentID).
		Select("AVG(score)").
		Scan(&avgScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取作业平均分失败", err.Error())
		return
	}

	// 计算作业最高分和最低分
	var highestScore float64
	var lowestScore float64

	if err := c.DB.Model(&models.Score{}).
		Where("assignment_id = ? AND score IS NOT NULL", assignmentID).
		Select("MAX(score)").
		Scan(&highestScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取最高分失败", err.Error())
		return
	}

	if err := c.DB.Model(&models.Score{}).
		Where("assignment_id = ? AND score IS NOT NULL", assignmentID).
		Select("MIN(score)").
		Scan(&lowestScore).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取最低分失败", err.Error())
		return
	}

	// 计算作业完成率
	var totalStudents int64
	var gradedStudents int64

	if err := c.DB.Model(&models.Student{}).
		Joins("JOIN assignments a ON students.class_id = a.class_id").
		Where("a.id = ?", assignmentID).
		Count(&totalStudents).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取学生总数失败", err.Error())
		return
	}

	if err := c.DB.Model(&models.Score{}).
		Where("assignment_id = ? AND score IS NOT NULL", assignmentID).
		Count(&gradedStudents).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取已批改学生数失败", err.Error())
		return
	}

	// 计算完成率
	completionRate := 0.0
	if totalStudents > 0 {
		completionRate = float64(gradedStudents) / float64(totalStudents) * 100
	}

	// 构建响应
	resp := map[string]interface{}{
		"average_score":    avgScore,
		"highest_score":    highestScore,
		"lowest_score":     lowestScore,
		"completion_rate":  completionRate,
		"total_students":   totalStudents,
		"graded_students":  gradedStudents,
	}

	c.SuccessResponse(ctx, resp)
}