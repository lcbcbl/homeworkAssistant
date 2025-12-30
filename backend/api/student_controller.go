package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"homework-assistant/models"
)

// StudentController 学生控制器
type StudentController struct {
	BaseController
}

// StudentRequest 学生请求结构体
type StudentRequest struct {
	ClassID        uint   `json:"class_id" binding:"required"`
	Name           string `json:"name" binding:"required"`
	StudentID      string `json:"student_id"`
	Gender         string `json:"gender"`
	Avatar         string `json:"avatar"`
	ParentContact  string `json:"parent_contact"`
	Remarks        string `json:"remarks"`
}

// StudentResponse 学生响应结构体
type StudentResponse struct {
	ID             uint   `json:"id"`
	ClassID        uint   `json:"class_id"`
	Name           string `json:"name"`
	StudentID      string `json:"student_id"`
	Gender         string `json:"gender"`
	Avatar         string `json:"avatar"`
	ParentContact  string `json:"parent_contact"`
	Remarks        string `json:"remarks"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	IsActive       bool   `json:"is_active"`
}

// NewStudentController 创建学生控制器实例
func NewStudentController(db *gorm.DB) *StudentController {
	return &StudentController{
		BaseController: NewBaseController(db),
	}
}

// GetClassStudents 获取班级学生列表
func (c *StudentController) GetClassStudents(ctx *gin.Context) {
	// 获取班级ID
	classIDStr := ctx.Param("classId")
	classID, err := strconv.ParseUint(classIDStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的班级ID", err.Error())
		return
	}

	var students []models.Student
	if err := c.DB.Where("class_id = ?", classID).Find(&students).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "获取学生列表失败", err.Error())
		return
	}

	// 转换为响应格式
	var resp []StudentResponse
	for _, student := range students {
		resp = append(resp, StudentResponse{
			ID:             student.ID,
			ClassID:        student.ClassID,
			Name:           student.Name,
			StudentID:      student.StudentID,
			Gender:         student.Gender,
			Avatar:         student.Avatar,
			ParentContact:  student.ParentContact,
			Remarks:        student.Remarks,
			CreatedAt:      student.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:      student.UpdatedAt.Format("2006-01-02 15:04:05"),
			IsActive:       student.IsActive,
		})
	}

	c.SuccessResponse(ctx, resp)
}

// CreateStudent 创建学生
func (c *StudentController) CreateStudent(ctx *gin.Context) {
	var req StudentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 创建学生
	student := models.Student{
		ClassID:        req.ClassID,
		Name:           req.Name,
		StudentID:      req.StudentID,
		Gender:         req.Gender,
		Avatar:         req.Avatar,
		ParentContact:  req.ParentContact,
		Remarks:        req.Remarks,
		IsActive:       true,
	}

	if err := c.DB.Create(&student).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "创建学生失败", err.Error())
		return
	}

	// 转换为响应格式
	resp := StudentResponse{
		ID:             student.ID,
		ClassID:        student.ClassID,
		Name:           student.Name,
		StudentID:      student.StudentID,
		Gender:         student.Gender,
		Avatar:         student.Avatar,
		ParentContact:  student.ParentContact,
		Remarks:        student.Remarks,
		CreatedAt:      student.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      student.UpdatedAt.Format("2006-01-02 15:04:05"),
		IsActive:       student.IsActive,
	}

	c.SuccessResponse(ctx, resp)
}

// GetStudentDetail 获取学生详情
func (c *StudentController) GetStudentDetail(ctx *gin.Context) {
	// 获取学生ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的学生ID", err.Error())
		return
	}

	// 查找学生
	var student models.Student
	if err := c.DB.First(&student, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "学生不存在", err.Error())
		return
	}

	// 转换为响应格式
	resp := StudentResponse{
		ID:             student.ID,
		ClassID:        student.ClassID,
		Name:           student.Name,
		StudentID:      student.StudentID,
		Gender:         student.Gender,
		Avatar:         student.Avatar,
		ParentContact:  student.ParentContact,
		Remarks:        student.Remarks,
		CreatedAt:      student.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      student.UpdatedAt.Format("2006-01-02 15:04:05"),
		IsActive:       student.IsActive,
	}

	c.SuccessResponse(ctx, resp)
}

// UpdateStudent 更新学生
func (c *StudentController) UpdateStudent(ctx *gin.Context) {
	// 获取学生ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的学生ID", err.Error())
		return
	}

	// 查找学生
	var student models.Student
	if err := c.DB.First(&student, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "学生不存在", err.Error())
		return
	}

	// 绑定请求参数
	var req StudentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 更新学生信息
	student.ClassID = req.ClassID
	student.Name = req.Name
	student.StudentID = req.StudentID
	student.Gender = req.Gender
	student.Avatar = req.Avatar
	student.ParentContact = req.ParentContact
	student.Remarks = req.Remarks

	if err := c.DB.Save(&student).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新学生失败", err.Error())
		return
	}

	// 转换为响应格式
	resp := StudentResponse{
		ID:             student.ID,
		ClassID:        student.ClassID,
		Name:           student.Name,
		StudentID:      student.StudentID,
		Gender:         student.Gender,
		Avatar:         student.Avatar,
		ParentContact:  student.ParentContact,
		Remarks:        student.Remarks,
		CreatedAt:      student.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:      student.UpdatedAt.Format("2006-01-02 15:04:05"),
		IsActive:       student.IsActive,
	}

	c.SuccessResponse(ctx, resp)
}

// DeleteStudent 删除学生
func (c *StudentController) DeleteStudent(ctx *gin.Context) {
	// 获取学生ID
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "无效的学生ID", err.Error())
		return
	}

	// 查找学生
	var student models.Student
	if err := c.DB.First(&student, id).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "学生不存在", err.Error())
		return
	}

	// 删除学生
	if err := c.DB.Delete(&student).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "删除学生失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, gin.H{"success": true})
}

// BatchCreateStudentRequest 批量创建学生请求结构体
type BatchCreateStudentRequest struct {
	ClassID  uint           `json:"class_id" binding:"required"`
	Students []models.Student `json:"students" binding:"required"`
}

// BatchCreateStudents 批量创建学生
func (c *StudentController) BatchCreateStudents(ctx *gin.Context) {
	var req BatchCreateStudentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 创建学生列表
	var students []models.Student
	for _, s := range req.Students {
		students = append(students, models.Student{
			ClassID:       req.ClassID,
			Name:          s.Name,
			StudentID:     s.StudentID,
			Gender:        s.Gender,
			Avatar:        s.Avatar,
			ParentContact: s.ParentContact,
			Remarks:       s.Remarks,
			IsActive:      true,
		})
	}

	// 批量创建学生
	if err := c.DB.CreateInBatches(students, 100).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "批量创建学生失败", err.Error())
		return
	}

	c.SuccessResponse(ctx, gin.H{"count": len(students)})
}