package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"homework-assistant/api"
	"homework-assistant/config"
	"homework-assistant/log"
	"homework-assistant/models"
)

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库连接
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Info("Database connected successfully")

	// 初始化路由
	router := gin.Default()

	// 初始化API路由
	initRoutes(router, db)

	// 启动服务器
	serverAddr := fmt.Sprintf(":%s", config.AppConfig.ServerPort)
	log.Infof("Server running on http://localhost%s", serverAddr)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// 初始化数据库连接
func initDB() (*gorm.DB, error) {
	// 数据库连接配置
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.AppConfig.DBUser,
		config.AppConfig.DBPassword,
		config.AppConfig.DBHost,
		config.AppConfig.DBPort,
		config.AppConfig.DBName,
	)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 先迁移其他表，不包含Score表
	log.Info("Auto migrating database tables...")
	// 按依赖顺序迁移表，避免外键约束错误
	err = db.AutoMigrate(
		&models.User{},            // 基础用户表，无外键依赖
		&models.Class{},           // 班级表，无外键依赖
		&models.ClassTeacherRel{}, // 班级-老师关联表，依赖User和Class
		// &models.Student{},         // 学生表，暂时不迁移，避免类型转换错误
		&models.Assignment{}, // 作业表，依赖Class
		&models.Share{},      // 分享表，依赖Assignment和User
	)

	if err != nil {
		return nil, err
	}

	// 单独处理Score表
	// 1. 先迁移表结构（不包含唯一索引）
	log.Info("Migrating score table without unique index...")
	db.Migrator().AutoMigrate(&models.Score{})

	// 2. 手动处理重复数据
	log.Info("Handling duplicate score records...")
	// 这里我们使用一个SQL查询来删除重复的记录，保留最新的一条
	db.Exec(`
		DELETE s1 FROM scores s1
		JOIN scores s2 ON s1.assignment_id = s2.assignment_id AND s1.student_id = s2.student_id AND s1.id < s2.id
	`)

	// 3. 现在添加唯一索引
	log.Info("Adding unique index to score table...")
	db.Migrator().CreateIndex(&models.Score{}, "idx_assignment_student")

	return db, nil
}

// 初始化API路由
func initRoutes(router *gin.Engine, db *gorm.DB) {
	// 添加CORS中间件
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 使用API模块的路由设置
	api.SetupRoutes(router, db)
}
