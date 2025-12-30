package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// BaseController 基础控制器
type BaseController struct {
	DB *gorm.DB
}

// Response 统一API响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// NewBaseController 创建基础控制器实例
func NewBaseController(db *gorm.DB) BaseController {
	return BaseController{DB: db}
}

// SuccessResponse 成功响应
func (c *BaseController) SuccessResponse(ctx *gin.Context, data interface{}) {
	ctx.JSON(200, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// ErrorResponse 错误响应
func (c *BaseController) ErrorResponse(ctx *gin.Context, code int, message string, errors interface{}) {
	ctx.JSON(code, Response{
		Code:    code,
		Message: message,
		Errors:  errors,
	})
}