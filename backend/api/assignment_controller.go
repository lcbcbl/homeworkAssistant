package api

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework-assistant/models"
	"homework-assistant/service"
)

// AssignmentController 作业控制器
type AssignmentController struct {
	BaseController
	GradingService *service.GradingService
}

// AssignmentRequest 作业请求结构体
type AssignmentRequest struct {
	ClassID     uint       `json:"class_id" binding:"required"`
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Type        string     `json:"type"`
	ScoreType   string     `json:"score_type"`
	FullScore   float64    `json:"full_score"`
	GradeConfig string     `json:"grade_config"`
	DueDate     *time.Time `json:"due_date"`
	Status      string     `json:"status"`
}

// AssignmentResponse 作业响应结构体
type AssignmentResponse struct {
	ID           uint    `json:"id"`
	ClassID      uint    `json:"class_id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Type         string  `json:"type"`
	ScoreType    string  `json:"score_type"`
	FullScore    float64 `json:"full_score"`
	GradeConfig  string  `json:"grade_config"`
	DueDate      string  `json:"due_date"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
	GradingCount int     `json:"gradingCount"`
	TotalCount   int     `json:"totalCount"`
}

// NewAssignmentController 创建作业控制器实例
func NewAssignmentController(db *gorm.DB) *AssignmentController {
	return &AssignmentController{
		BaseController: NewBaseController(db),
		GradingService: service.NewGradingService(db),
	}
}

// GetClassAssignments 获取班级作业列表
func (c *AssignmentController) GetClassAssignments(ctx *gin.Context) {
	// 获取班级ID
	classIDStr := ctx.Param("classId")
	classID, err := strconv.ParseUint(classIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的班级ID", err.Error())
		return
	}

	var assignments []models.Assignment
	if err := c.DB.Where("class_id = ?", classID).Find(&assignments).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取作业列表失败", err.Error())
		return
	}

	// 获取班级学生总数
	var studentCount int64
	if err := c.DB.Model(&models.Student{}).Where("class_id = ?", classID).Count(&studentCount).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取学生数量失败", err.Error())
		return
	}

	// 转换为响应格式
	var resp []AssignmentResponse
	for _, assignment := range assignments {
		// 获取已批改学生数量
		var gradingCount int64
		if err := c.DB.Model(&models.Score{}).Where("assignment_id = ? AND score IS NOT NULL", assignment.ID).Count(&gradingCount).Error; err != nil {
			c.ErrorResponse(ctx, http.StatusInternalServerError, "获取批改进度失败", err.Error())
			return
		}

		dueDateStr := ""
		if assignment.DueDate != nil {
			dueDateStr = assignment.DueDate.Format("2006-01-02 15:04:05")
		}
		resp = append(resp, AssignmentResponse{
			ID:           assignment.ID,
			ClassID:      assignment.ClassID,
			Title:        assignment.Title,
			Description:  assignment.Description,
			Type:         string(assignment.Type),
			ScoreType:    string(assignment.ScoreType),
			FullScore:    assignment.FullScore,
			GradeConfig:  assignment.GradeConfig,
			DueDate:      dueDateStr,
			Status:       string(assignment.Status),
			CreatedAt:    assignment.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    assignment.UpdatedAt.Format("2006-01-02 15:04:05"),
			GradingCount: int(gradingCount),
			TotalCount:   int(studentCount),
		})
	}

	c.SuccessResponse(ctx, resp)
}

// CreateAssignment 创建作业
func (c *AssignmentController) CreateAssignment(ctx *gin.Context) {
	var req AssignmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 设置默认值
	assignmentType := models.AssignmentTypeHomework
	if req.Type != "" {
		assignmentType = models.AssignmentType(req.Type)
	}

	scoreType := models.ScoreTypePercentage
	if req.ScoreType != "" {
		scoreType = models.ScoreType(req.ScoreType)
	}

	if req.FullScore == 0 {
		req.FullScore = 100.00
	}

	assignmentStatus := models.AssignmentStatusGrading
	if req.Status != "" {
		assignmentStatus = models.AssignmentStatus(req.Status)
	}

	// 创建作业
	assignment := models.Assignment{
		ClassID:     req.ClassID,
		Title:       req.Title,
		Description: req.Description,
		Type:        assignmentType,
		ScoreType:   scoreType,
		FullScore:   req.FullScore,
		GradeConfig: req.GradeConfig,
		DueDate:     req.DueDate,
		Status:      assignmentStatus,
	}

	if err := c.DB.Create(&assignment).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "创建作业失败", err.Error())
		return
	}

	// 转换为响应格式
	dueDateStr := ""
	if assignment.DueDate != nil {
		dueDateStr = assignment.DueDate.Format("2006-01-02 15:04:05")
	}

	resp := AssignmentResponse{
		ID:          assignment.ID,
		ClassID:     assignment.ClassID,
		Title:       assignment.Title,
		Description: assignment.Description,
		Type:        string(assignment.Type),
		ScoreType:   string(assignment.ScoreType),
		FullScore:   assignment.FullScore,
		GradeConfig: assignment.GradeConfig,
		DueDate:     dueDateStr,
		Status:      string(assignment.Status),
		CreatedAt:   assignment.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   assignment.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// GetAssignmentDetail 获取作业详情
func (c *AssignmentController) GetAssignmentDetail(ctx *gin.Context) {
	// 获取作业ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 查找作业
	var assignment models.Assignment
	if err := c.DB.First(&assignment, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "作业不存在", err.Error())
		return
	}

	// 转换为响应格式
	dueDateStr := ""
	if assignment.DueDate != nil {
		dueDateStr = assignment.DueDate.Format("2006-01-02 15:04:05")
	}
	resp := AssignmentResponse{
		ID:          assignment.ID,
		ClassID:     assignment.ClassID,
		Title:       assignment.Title,
		Description: assignment.Description,
		Type:        string(assignment.Type),
		ScoreType:   string(assignment.ScoreType),
		FullScore:   assignment.FullScore,
		GradeConfig: assignment.GradeConfig,
		DueDate:     dueDateStr,
		Status:      string(assignment.Status),
		CreatedAt:   assignment.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   assignment.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// GetPendingStudents 获取待批改学生列表
func (c *AssignmentController) GetPendingStudents(ctx *gin.Context) {
	// 获取作业ID
	assignmentIDStr := ctx.Param("id")
	assignmentID, err := strconv.ParseUint(assignmentIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 使用service层获取待批改学生列表
	pendingStudents, err := c.GradingService.GetPendingStudents(uint(assignmentID))
	if err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取待批改学生列表失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, pendingStudents)
}

// GetAssignmentGradingInfo 获取作业批改信息（包含待批改和已批改学生）
func (c *AssignmentController) GetAssignmentGradingInfo(ctx *gin.Context) {
	// 获取作业ID
	assignmentIDStr := ctx.Param("id")
	assignmentID, err := strconv.ParseUint(assignmentIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 使用service层获取作业批改信息
	pendingStudents, gradedStudents, err := c.GradingService.GetAssignmentStudents(uint(assignmentID))
	if err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取作业批改信息失败", err.Error())
		return
	}

	// 转换成绩数据格式
	var respGradedStudents []map[string]interface{}
	for _, score := range gradedStudents {
		// 获取学生信息
		var student models.Student
		if err := c.DB.First(&student, score.StudentID).Error; err != nil {
			continue
		}

		respScore := map[string]interface{}{
			"id":                score.ID,
			"assignment_id":     score.AssignmentID,
			"student_id":        score.StudentID,
			"name":              student.Name,
			"student_id_number": student.StudentID,
			"grade":             score.Grade,
			"comments":          score.Comments,
			"graded_at":         score.GradedAt.Format("2006-01-02 15:04:05"),
			"created_at":        score.CreatedAt.Format("2006-01-02 15:04:05"),
			"updated_at":        score.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
		if score.Score != nil {
			respScore["score"] = *score.Score
		} else {
			respScore["score"] = nil
		}
		respGradedStudents = append(respGradedStudents, respScore)
	}

	// 构建响应
	resp := gin.H{
		"pendingStudents": pendingStudents,
		"gradedStudents":  respGradedStudents,
	}

	c.SuccessResponse(ctx, resp)
}

// UpdateAssignment 更新作业
func (c *AssignmentController) UpdateAssignment(ctx *gin.Context) {
	// 获取作业ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 查找作业
	var assignment models.Assignment
	if err := c.DB.First(&assignment, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "作业不存在", err.Error())
		return
	}

	// 绑定请求参数
	var req AssignmentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 更新作业信息
	assignment.ClassID = req.ClassID
	assignment.Title = req.Title
	assignment.Description = req.Description
	assignment.Type = models.AssignmentType(req.Type)
	assignment.ScoreType = models.ScoreType(req.ScoreType)
	assignment.FullScore = req.FullScore
	assignment.GradeConfig = req.GradeConfig
	assignment.DueDate = req.DueDate
	assignment.Status = models.AssignmentStatus(req.Status)

	if err := c.DB.Save(&assignment).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新作业失败", err.Error())
		return
	}

	fmt.Println(assignment)

	// 转换为响应格式
	dueDateStr := ""
	if assignment.DueDate != nil {
		dueDateStr = assignment.DueDate.Format("2006-01-02 15:04:05")
	}
	resp := AssignmentResponse{
		ID:          assignment.ID,
		ClassID:     assignment.ClassID,
		Title:       assignment.Title,
		Description: assignment.Description,
		Type:        string(assignment.Type),
		ScoreType:   string(assignment.ScoreType),
		FullScore:   assignment.FullScore,
		GradeConfig: assignment.GradeConfig,
		DueDate:     dueDateStr,
		Status:      string(assignment.Status),
		CreatedAt:   assignment.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   assignment.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// UpdateAssignmentStatus 更新作业状态
func (c *AssignmentController) UpdateAssignmentStatus(ctx *gin.Context) {
	// 获取作业ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 查找作业
	var assignment models.Assignment
	if err := c.DB.First(&assignment, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "作业不存在", err.Error())
		return
	}

	// 绑定请求参数
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 更新作业状态
	assignment.Status = models.AssignmentStatus(req.Status)

	if err := c.DB.Save(&assignment).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新作业状态失败", err.Error())
		return
	}

	// 转换为响应格式
	dueDateStr := ""
	if assignment.DueDate != nil {
		dueDateStr = assignment.DueDate.Format("2006-01-02 15:04:05")
	}
	resp := AssignmentResponse{
		ID:          assignment.ID,
		ClassID:     assignment.ClassID,
		Title:       assignment.Title,
		Description: assignment.Description,
		Type:        string(assignment.Type),
		ScoreType:   string(assignment.ScoreType),
		FullScore:   assignment.FullScore,
		GradeConfig: assignment.GradeConfig,
		DueDate:     dueDateStr,
		Status:      string(assignment.Status),
		CreatedAt:   assignment.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   assignment.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// DeleteAssignment 删除作业
func (c *AssignmentController) DeleteAssignment(ctx *gin.Context) {
	// 获取作业ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	// 查找作业
	var assignment models.Assignment
	if err := c.DB.First(&assignment, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "作业不存在", err.Error())
		return
	}

	// 删除作业
	if err := c.DB.Delete(&assignment).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "删除作业失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, gin.H{"success": true})
}

// GetPendingAssignments 获取待批改作业列表
func (c *AssignmentController) GetPendingAssignments(ctx *gin.Context) {
	// 查询所有批改中的作业
	var assignments []models.Assignment
	if err := c.DB.Where("status = ?", models.AssignmentStatusGrading).Find(&assignments).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取待批改作业失败", err.Error())
		return
	}

	// 准备响应数据
	type PendingAssignment struct {
		ID           uint   `json:"id"`
		Title        string `json:"title"`
		ClassName    string `json:"className"`
		PendingCount int64  `json:"pendingCount"`
		TotalCount   int64  `json:"totalCount"`
		Status       string `json:"status"`
	}

	var resp []PendingAssignment

	// 遍历作业，统计待批改数量
	for _, assignment := range assignments {
		// 查询班级名称
		var class models.Class
		if err := c.DB.First(&class, assignment.ClassID).Error; err != nil {
			continue // 跳过找不到班级的作业
		}

		// 统计班级学生总数
		var totalCount int64
		c.DB.Model(&models.Student{}).Where("class_id = ?", assignment.ClassID).Count(&totalCount)

		// 统计已批改的学生数（同时考虑score和grade字段）
		var gradedCount int64
		c.DB.Model(&models.Score{}).Where("assignment_id = ? AND (score IS NOT NULL OR grade IS NOT NULL)", assignment.ID).Count(&gradedCount)

		// 计算待批改数量：班级学生总数 - 已批改学生数
		pendingCount := totalCount - gradedCount

		// 不管待批改数量是否大于0，都返回作业，以便前端显示
		resp = append(resp, PendingAssignment{
			ID:           assignment.ID,
			Title:        assignment.Title,
			ClassName:    class.Name,
			PendingCount: pendingCount,
			TotalCount:   totalCount,
			Status:       string(assignment.Status),
		})
	}

	c.SuccessResponse(ctx, resp)
}
