package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework-assistant/models"
)

// ScoreController 成绩控制器
type ScoreController struct {
	BaseController
}

// ScoreRequest 成绩请求结构体
type ScoreRequest struct {
	AssignmentID uint      `json:"assignment_id" binding:"required"`
	StudentID    uint      `json:"student_id" binding:"required"`
	Score        float64   `json:"score"`
	Grade        string    `json:"grade"`
	Comments     string    `json:"comments"`
	GradedAt     time.Time `json:"graded_at"`
}

// ScoreResponse 成绩响应结构体
type ScoreResponse struct {
	ID           uint    `json:"id"`
	AssignmentID uint    `json:"assignment_id"`
	StudentID    uint    `json:"student_id"`
	Score        float64 `json:"score"`
	Grade        string  `json:"grade"`
	Comments     string  `json:"comments"`
	GradedAt     string  `json:"graded_at"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
}

// BatchScoreRequest 批量成绩请求结构体
type BatchScoreRequest struct {
	Scores []ScoreRequest `json:"scores" binding:"required"`
}

// NewScoreController 创建成绩控制器实例
func NewScoreController(db *gorm.DB) *ScoreController {
	return &ScoreController{
		BaseController: NewBaseController(db),
	}
}

// GetAssignmentScores 获取作业成绩列表
func (c *ScoreController) GetAssignmentScores(ctx *gin.Context) {
	// 获取作业ID
	assignmentIDStr := ctx.Param("assignmentId")
	assignmentID, err := strconv.ParseUint(assignmentIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的作业ID", err.Error())
		return
	}

	var scores []models.Score
	if err := c.DB.Where("assignment_id = ?", assignmentID).Find(&scores).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取成绩列表失败", err.Error())
		return
	}

	// 转换为响应格式
	var resp []ScoreResponse
	for _, score := range scores {
		scoreValue := 0.0
		if score.Score != nil {
			scoreValue = *score.Score
		}
		resp = append(resp, ScoreResponse{
			ID:           score.ID,
			AssignmentID: score.AssignmentID,
			StudentID:    score.StudentID,
			Score:        scoreValue,
			Grade:        score.Grade,
			Comments:     score.Comments,
			GradedAt:     score.GradedAt.Format("2006-01-02 15:04:05"),
			CreatedAt:    score.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    score.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.SuccessResponse(ctx, resp)
}

// CreateScore 创建或更新成绩
func (c *ScoreController) CreateScore(ctx *gin.Context) {
	var req ScoreRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 设置默认值
	if req.GradedAt.IsZero() {
		req.GradedAt = time.Now()
	}

	// 创建或更新成绩
	scoreValue := req.Score
	score := models.Score{
		AssignmentID: req.AssignmentID,
		StudentID:    req.StudentID,
		Score:        &scoreValue,
		Grade:        req.Grade,
		Comments:     req.Comments,
		GradedAt:     req.GradedAt,
	}

	// 使用UPSERT：如果存在则更新，否则创建
	if err := c.DB.Where("assignment_id = ? AND student_id = ?", req.AssignmentID, req.StudentID).Assign(score).FirstOrCreate(&score).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "保存成绩失败", err.Error())
		return
	}

	// 转换为响应格式
	resp := ScoreResponse{
		ID:           score.ID,
		AssignmentID: score.AssignmentID,
		StudentID:    score.StudentID,
		Score:        *score.Score,
		Grade:        score.Grade,
		Comments:     score.Comments,
		GradedAt:     score.GradedAt.Format("2006-01-02 15:04:05"),
		CreatedAt:    score.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:    score.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// UpdateScore 更新成绩
func (c *ScoreController) UpdateScore(ctx *gin.Context) {
	// 获取成绩ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的成绩ID", err.Error())
		return
	}

	// 查找成绩
	var score models.Score
	if err := c.DB.First(&score, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "成绩不存在", err.Error())
		return
	}

	// 绑定请求参数
	var req ScoreRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 更新成绩信息
	scoreValue := req.Score
	score.AssignmentID = req.AssignmentID
	score.StudentID = req.StudentID
	score.Score = &scoreValue
	score.Grade = req.Grade
	score.Comments = req.Comments
	score.GradedAt = req.GradedAt

	if err := c.DB.Save(&score).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新成绩失败", err.Error())
		return
	}

	// 转换为响应格式
	resp := ScoreResponse{
		ID:           score.ID,
		AssignmentID: score.AssignmentID,
		StudentID:    score.StudentID,
		Score:        *score.Score,
		Grade:        score.Grade,
		Comments:     score.Comments,
		GradedAt:     score.GradedAt.Format("2006-01-02 15:04:05"),
		CreatedAt:    score.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:    score.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// BatchCreateScores 批量创建成绩
func (c *ScoreController) BatchCreateScores(ctx *gin.Context) {
	var req BatchScoreRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 创建成绩切片
	var scores []models.Score
	now := time.Now()

	for _, scoreReq := range req.Scores {
		gradedAt := now
		if !scoreReq.GradedAt.IsZero() {
			gradedAt = scoreReq.GradedAt
		}

		scoreValue := scoreReq.Score
		scores = append(scores, models.Score{
			AssignmentID: scoreReq.AssignmentID,
			StudentID:    scoreReq.StudentID,
			Score:        &scoreValue,
			Grade:        scoreReq.Grade,
			Comments:     scoreReq.Comments,
			GradedAt:     gradedAt,
		})
	}

	// 批量创建成绩
	if err := c.DB.Create(&scores).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "批量创建成绩失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, gin.H{"success": true, "count": len(scores)})
}
