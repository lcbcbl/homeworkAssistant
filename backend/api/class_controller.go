package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework-assistant/models"
)

// ClassController 班级控制器
type ClassController struct {
	BaseController
}

// ClassRequest 班级请求结构体
type ClassRequest struct {
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Subjects    []string                 `json:"subjects"`
	Students    []map[string]interface{} `json:"students"`
}

// ClassResponse 班级响应结构体
type ClassResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	IsActive     bool   `json:"is_active"`
	StudentCount int    `json:"studentCount"`
}

// NewClassController 创建班级控制器实例
func NewClassController(db *gorm.DB) *ClassController {
	return &ClassController{
		BaseController: NewBaseController(db),
	}
}

// GetClassList 获取班级列表
func (c *ClassController) GetClassList(ctx *gin.Context) {
	var classes []models.Class
	if err := c.DB.Find(&classes).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取班级列表失败", err.Error())
		return
	}

	// 转换为响应格式
	var resp []ClassResponse
	for _, class := range classes {
		resp = append(resp, ClassResponse{
			ID:          class.ID,
			Name:        class.Name,
			Description: class.Description,
			CreatedAt:   class.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   class.UpdatedAt.Format("2006-01-02 15:04:05"),
			IsActive:    class.IsActive,
		})
	}

	c.SuccessResponse(ctx, resp)
}

// CreateClass 创建班级
func (c *ClassController) CreateClass(ctx *gin.Context) {
	var req ClassRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 创建班级
	class := models.Class{
		Name:        req.Name,
		Description: req.Description,
		IsActive:    true,
	}

	if err := c.DB.Create(&class).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "创建班级失败", err.Error())
		return
	}

	// 获取当前用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取用户信息失败", "")
		return
	}

	// 为班级添加默认的教师关联记录
	for _, subject := range req.Subjects {
		classTeacherRel := models.ClassTeacherRel{
			ClassID: class.ID,
			UserID:  userID.(uint),
			Subject: subject,
			Role:    "main",
		}
		if err := c.DB.Create(&classTeacherRel).Error; err != nil {
			c.ErrorResponse(ctx, http.StatusInternalServerError, "创建班级教师关联失败", err.Error())
			return
		}
	}

	// 转换为响应格式
	resp := ClassResponse{
		ID:          class.ID,
		Name:        class.Name,
		Description: class.Description,
		CreatedAt:   class.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   class.UpdatedAt.Format("2006-01-02 15:04:05"),
		IsActive:    class.IsActive,
	}

	c.SuccessResponse(ctx, resp)
}

// GetClassDetail 获取班级详情
func (c *ClassController) GetClassDetail(ctx *gin.Context) {
	// 获取班级ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的班级ID", err.Error())
		return
	}

	// 查找班级
	var class models.Class
	if err := c.DB.First(&class, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "班级不存在", err.Error())
		return
	}

	// 转换为响应格式
	resp := ClassResponse{
		ID:          class.ID,
		Name:        class.Name,
		Description: class.Description,
		CreatedAt:   class.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   class.UpdatedAt.Format("2006-01-02 15:04:05"),
		IsActive:    class.IsActive,
	}

	c.SuccessResponse(ctx, resp)
}

// UpdateClass 更新班级
func (c *ClassController) UpdateClass(ctx *gin.Context) {
	// 获取班级ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的班级ID", err.Error())
		return
	}

	// 查找班级
	var class models.Class
	if err := c.DB.First(&class, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "班级不存在", err.Error())
		return
	}

	// 绑定请求参数到map，这样可以只更新提供的字段
	var updates map[string]interface{}
	if err := ctx.ShouldBindJSON(&updates); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 更新班级信息，只更新提供的字段
	if err := c.DB.Model(&class).Updates(updates).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新班级失败", err.Error())
		return
	}

	// 重新查询班级信息，确保返回的是最新数据
	if err := c.DB.First(&class, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取更新后的班级信息失败", err.Error())
		return
	}

	// 转换为响应格式
	resp := ClassResponse{
		ID:          class.ID,
		Name:        class.Name,
		Description: class.Description,
		CreatedAt:   class.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   class.UpdatedAt.Format("2006-01-02 15:04:05"),
		IsActive:    class.IsActive,
	}

	c.SuccessResponse(ctx, resp)
}

// DeleteClass 删除班级
func (c *ClassController) DeleteClass(ctx *gin.Context) {
	// 获取班级ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的班级ID", err.Error())
		return
	}

	// 查找班级
	var class models.Class
	if err := c.DB.First(&class, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "班级不存在", err.Error())
		return
	}

	// 删除班级
	if err := c.DB.Delete(&class).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "删除班级失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, gin.H{"success": true})
}
