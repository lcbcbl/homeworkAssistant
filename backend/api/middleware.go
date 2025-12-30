package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"homework-assistant/config"
	"homework-assistant/log"
)

// JWTMiddleware JWT认证中间件
func JWTMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 从请求头获取Authorization令牌
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, Response{
				Code:    http.StatusUnauthorized,
				Message: "未提供认证令牌",
			})
			ctx.Abort()
			return
		}

		// 检查令牌格式
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			ctx.JSON(http.StatusUnauthorized, Response{
				Code:    http.StatusUnauthorized,
				Message: "认证令牌格式错误",
			})
			ctx.Abort()
			return
		}

		// 解析令牌
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (interface{}, error) {
			// 验证签名算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("意外的签名方法: %v", token.Header["alg"])
			}
			return []byte(config.AppConfig.JWTSecret), nil
		})

		if err != nil {
			log.Errorf("JWT解析错误: %v", err)
			ctx.JSON(http.StatusUnauthorized, Response{
				Code:    http.StatusUnauthorized,
				Message: "无效的认证令牌",
				Errors:  err.Error(),
			})
			ctx.Abort()
			return
		}

		// 检查令牌是否有效
		if !token.Valid {
			ctx.JSON(http.StatusUnauthorized, Response{
				Code:    http.StatusUnauthorized,
				Message: "认证令牌无效",
			})
			ctx.Abort()
			return
		}

		// 将用户信息存储到上下文
		ctx.Set("user_id", claims.UserID)
		ctx.Set("username", claims.Username)
		ctx.Set("role", claims.Role)

		// 继续处理请求
		ctx.Next()
	}
}

// LoggerMiddleware 日志中间件，记录所有HTTP请求
func LoggerMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 开始时间
		startTime := time.Now()

		// 处理请求
		ctx.Next()

		// 结束时间
		endTime := time.Now()
		// 执行时间
		latency := endTime.Sub(startTime)

		// 请求方法
		method := ctx.Request.Method
		// 请求路径
		path := ctx.Request.URL.Path
		// 状态码
		statusCode := ctx.Writer.Status()
		// 请求IP
		clientIP := ctx.ClientIP()

		// 记录日志
		log.Infof("%s | %3d | %13v | %15s | %s",
			method,
			statusCode,
			latency,
			clientIP,
			path,
		)
	}
}
