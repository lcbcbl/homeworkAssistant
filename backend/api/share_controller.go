package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework-assistant/models"
)

// ShareController 分享控制器
type ShareController struct {
	BaseController
}

// ShareRequest 分享请求结构体
type ShareRequest struct {
	AssignmentID uint      `json:"assignment_id" binding:"required"`
	UserID       uint      `json:"user_id" binding:"required"`
	ShareType    string    `json:"share_type" binding:"required"`
	TargetID     string    `json:"target_id"`
	TargetName   string    `json:"target_name"`
	ShareCode    string    `json:"share_code"`
	ShareTime    time.Time `json:"share_time"`
	ExpiresAt    time.Time `json:"expires_at" binding:"required"`
}

// ShareResponse 分享响应结构体
type ShareResponse struct {
	ID            uint      `json:"id"`
	AssignmentID  uint      `json:"assignment_id"`
	UserID        uint      `json:"user_id"`
	ShareType     string    `json:"share_type"`
	TargetID      string    `json:"target_id"`
	TargetName    string    `json:"target_name"`
	ShareCode     string    `json:"share_code"`
	ShareTime     string    `json:"share_time"`
	AccessCount   int       `json:"access_count"`
	ExpiresAt     string    `json:"expires_at"`
	CreatedAt     string    `json:"created_at"`
	UpdatedAt     string    `json:"updated_at"`
}

// NewShareController 创建分享控制器实例
func NewShareController(db *gorm.DB) *ShareController {
	return &ShareController{
		BaseController: NewBaseController(db),
	}
}

// CreateShare 创建分享
func (c *ShareController) CreateShare(ctx *gin.Context) {
	var req ShareRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 设置默认值
	if req.ShareTime.IsZero() {
		req.ShareTime = time.Now()
	}
	if req.ShareCode == "" {
		// 生成随机分享码，这里简化处理，实际应该使用更复杂的生成逻辑
		req.ShareCode = generateShareCode()
	}

	// 创建分享
	share := models.Share{
		AssignmentID: req.AssignmentID,
		UserID:       req.UserID,
		ShareType:    req.ShareType,
		TargetID:     req.TargetID,
		TargetName:   req.TargetName,
		ShareCode:    req.ShareCode,
		ShareTime:    req.ShareTime,
		ExpiresAt:    req.ExpiresAt,
		AccessCount:  0,
	}

	if err := c.DB.Create(&share).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "创建分享失败", err.Error())
		return
	}

	// 构建响应
	resp := ShareResponse{
		ID:            share.ID,
		AssignmentID:  share.AssignmentID,
		UserID:        share.UserID,
		ShareType:     share.ShareType,
		TargetID:      share.TargetID,
		TargetName:    share.TargetName,
		ShareCode:     share.ShareCode,
		ShareTime:     share.ShareTime.Format("2006-01-02 15:04:05"),
		AccessCount:   share.AccessCount,
		ExpiresAt:     share.ExpiresAt.Format("2006-01-02 15:04:05"),
		CreatedAt:     share.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:     share.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	c.SuccessResponse(ctx, resp)
}

// GetShareContent 获取分享内容
func (c *ShareController) GetShareContent(ctx *gin.Context) {
	// 获取分享码
	shareCode := ctx.Param("code")

	// 查找分享
	var share models.Share
	if err := c.DB.Where("share_code = ? AND expires_at > ?", shareCode, time.Now()).First(&share).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "分享不存在或已过期", err.Error())
		return
	}

	// 更新访问次数
	if err := c.DB.Model(&share).Update("access_count", share.AccessCount+1).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新访问次数失败", err.Error())
		return
	}

	// 获取作业信息
	var assignment models.Assignment
	if err := c.DB.First(&assignment, share.AssignmentID).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取作业信息失败", err.Error())
		return
	}

	// 获取成绩列表
	var scores []models.Score
	if err := c.DB.Where("assignment_id = ?", share.AssignmentID).Find(&scores).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取成绩列表失败", err.Error())
		return
	}

	// 构建响应
	resp := map[string]interface{}{
		"share":      share,
		"assignment": assignment,
		"scores":     scores,
	}

	c.SuccessResponse(ctx, resp)
}

// GetShareList 获取分享记录
func (c *ShareController) GetShareList(ctx *gin.Context) {
	var shares []models.Share
	if err := c.DB.Find(&shares).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取分享记录失败", err.Error())
		return
	}

	// 转换为响应格式
	var resp []ShareResponse
	for _, share := range shares {
		resp = append(resp, ShareResponse{
			ID:            share.ID,
			AssignmentID:  share.AssignmentID,
			UserID:        share.UserID,
			ShareType:     share.ShareType,
			TargetID:      share.TargetID,
			TargetName:    share.TargetName,
			ShareCode:     share.ShareCode,
			ShareTime:     share.ShareTime.Format("2006-01-02 15:04:05"),
			AccessCount:   share.AccessCount,
			ExpiresAt:     share.ExpiresAt.Format("2006-01-02 15:04:05"),
			CreatedAt:     share.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:     share.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.SuccessResponse(ctx, resp)
}

// DeleteShare 删除分享
func (c *ShareController) DeleteShare(ctx *gin.Context) {
	// 获取分享ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的分享ID", err.Error())
		return
	}

	// 查找分享
	var share models.Share
	if err := c.DB.First(&share, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "分享不存在", err.Error())
		return
	}

	// 删除分享
	if err := c.DB.Delete(&share).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "删除分享失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, gin.H{"success": true})
}

// generateShareCode 生成随机分享码
func generateShareCode() string {
	// 这里简化处理，实际应该使用更复杂的生成逻辑，比如UUID或随机字符串
	return "share_" + strconv.FormatInt(time.Now().UnixNano(), 10)
}