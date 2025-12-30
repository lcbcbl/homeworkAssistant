package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"homework-assistant/config"
	"homework-assistant/models"
)

// AuthController 认证控制器
type AuthController struct {
	BaseController
}

// LoginRequest 登录请求结构体
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserResponse 用户响应结构体
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Avatar    string    `json:"avatar"`
	Role      string    `json:"role"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// LoginResponse 登录响应结构体
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// NewAuthController 创建认证控制器实例
func NewAuthController(db *gorm.DB) *AuthController {
	return &AuthController{
		BaseController: NewBaseController(db),
	}
}

// Login 用户登录
func (c *AuthController) Login(ctx *gin.Context) {
	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	if resp, ok := c.tryTestAccount(req); ok {
		c.SuccessResponse(ctx, resp)
		return
	}

	// 查找用户
	var user models.User
	if err := c.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusUnauthorized, "用户名或密码错误", nil)
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.ErrorResponse(ctx, http.StatusUnauthorized, "用户名或密码错误", nil)
		return
	}

	// 生成JWT令牌
	token, err := generateToken(user.ID, user.Username, user.Role)
	if err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "生成令牌失败", err.Error())
		return
	}

	// 构建响应
	resp := LoginResponse{
		Token: token,
		User: UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Name:      user.Name,
			Avatar:    user.Avatar,
			Role:      user.Role,
			Phone:     user.Phone,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
	}

	c.SuccessResponse(ctx, resp)
}

func (c *AuthController) tryTestAccount(req LoginRequest) (LoginResponse, bool) {
	// 查找用户
	if req.Username != "123" || req.Password != "123456aaa" {
		return LoginResponse{}, false
	}

	user := models.User{
		ID:       1,
		Username: "123",
		Name:     "测试用户",
		Avatar:   "https://example.com/avatar.jpg",
		Role:     "user",
		Phone:    "12345678901",
		Email:    "user@example.com",
	}
	// 生成JWT令牌
	token, err := generateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return LoginResponse{}, false
	}
	// 构建响应
	resp := LoginResponse{
		Token: token,
		User: UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Name:      user.Name,
			Avatar:    user.Avatar,
			Role:      user.Role,
			Phone:     user.Phone,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
		},
	}

	return resp, true
}

// Logout 用户登出
func (c *AuthController) Logout(ctx *gin.Context) {
	// 在客户端实现登出逻辑，清除本地存储的token
	c.SuccessResponse(ctx, gin.H{"success": true})
}

// GetProfile 获取个人资料
func (c *AuthController) GetProfile(ctx *gin.Context) {
	// 从JWT令牌中获取用户ID
	userID := ctx.GetUint("user_id")

	// 查找用户
	var user models.User
	if err := c.DB.First(&user, userID).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "用户不存在", nil)
		return
	}

	// 构建响应
	resp := UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Avatar:    user.Avatar,
		Role:      user.Role,
		Phone:     user.Phone,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	c.SuccessResponse(ctx, resp)
}

// UpdateProfileRequest 更新个人资料请求结构体
type UpdateProfileRequest struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
}

// UpdateProfile 更新个人资料
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	// 从JWT令牌中获取用户ID
	userID := ctx.GetUint("user_id")

	var req UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ErrorResponse(ctx, http.StatusBadRequest, "参数错误", err.Error())
		return
	}

	// 查找并更新用户
	var user models.User
	if err := c.DB.First(&user, userID).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusNotFound, "用户不存在", nil)
		return
	}

	// 更新用户信息
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	if err := c.DB.Save(&user).Error; err != nil {
		c.ErrorResponse(ctx, http.StatusInternalServerError, "更新失败", err.Error())
		return
	}

	// 构建响应
	resp := UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Avatar:    user.Avatar,
		Role:      user.Role,
		Phone:     user.Phone,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	c.SuccessResponse(ctx, resp)
}

// Claims JWT声明结构体
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// generateToken 生成JWT令牌
func generateToken(userID uint, username, role string) (string, error) {
	// 设置JWT声明
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.AppConfig.JWTExpiresIn) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// 生成令牌
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名令牌
	tokenString, err := token.SignedString([]byte(config.AppConfig.JWTSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
