package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes 设置API路由
func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	// API v1 路由组
	v1 := router.Group("/api/v1")
	// 添加日志中间件
	v1.Use(LoggerMiddleware())
	{
		// 健康检查
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "Service is running",
			})
		})

		// 认证路由（无需认证）
		authRoutes := v1.Group("/auth")
		{
			authController := NewAuthController(db)
			authRoutes.POST("/login", authController.Login)
			authRoutes.POST("/logout", JWTMiddleware(db), authController.Logout)
			authRoutes.GET("/profile", JWTMiddleware(db), authController.GetProfile)
			authRoutes.PUT("/profile", JWTMiddleware(db), authController.UpdateProfile)
		}

		// 班级路由（需要认证）
		classRoutes := v1.Group("/classes")
		classRoutes.Use(JWTMiddleware(db))
		{
			classController := NewClassController(db)
			classRoutes.GET("", classController.GetClassList)
			classRoutes.POST("", classController.CreateClass)
			classRoutes.GET("/:id", classController.GetClassDetail)
			classRoutes.PUT("/:id", classController.UpdateClass)
			classRoutes.DELETE("/:id", classController.DeleteClass)
		}

		// 学生路由（需要认证）
		studentRoutes := v1.Group("/students")
		studentRoutes.Use(JWTMiddleware(db))
		{
			studentController := NewStudentController(db)
			studentRoutes.GET("/class/:classId", studentController.GetClassStudents)
			studentRoutes.POST("", studentController.CreateStudent)
			studentRoutes.GET("/:id", studentController.GetStudentDetail)
			studentRoutes.PUT("/:id", studentController.UpdateStudent)
			studentRoutes.DELETE("/:id", studentController.DeleteStudent)
			studentRoutes.POST("/batch", studentController.BatchCreateStudents)
		}

		// 作业路由（需要认证）
		assignmentRoutes := v1.Group("/assignments")
		assignmentRoutes.Use(JWTMiddleware(db))
		{
			assignmentController := NewAssignmentController(db)
			assignmentRoutes.GET("/class/:classId", assignmentController.GetClassAssignments)
			assignmentRoutes.GET("/pending", assignmentController.GetPendingAssignments)
			assignmentRoutes.POST("", assignmentController.CreateAssignment)
			assignmentRoutes.GET("/:id", assignmentController.GetAssignmentDetail)
			assignmentRoutes.PUT("/:id", assignmentController.UpdateAssignment)
			assignmentRoutes.DELETE("/:id", assignmentController.DeleteAssignment)
			assignmentRoutes.PUT("/:id/status", assignmentController.UpdateAssignmentStatus)
			assignmentRoutes.GET("/:id/pending-students", assignmentController.GetPendingStudents)
			assignmentRoutes.GET("/:id/grading-info", assignmentController.GetAssignmentGradingInfo)
		}

		// 成绩路由（需要认证）
		scoreRoutes := v1.Group("/scores")
		scoreRoutes.Use(JWTMiddleware(db))
		{
			scoreController := NewScoreController(db)
			scoreRoutes.GET("/assignment/:assignmentId", scoreController.GetAssignmentScores)
			scoreRoutes.POST("", scoreController.CreateScore)
			scoreRoutes.PUT("/:id", scoreController.UpdateScore)
			scoreRoutes.POST("/batch", scoreController.BatchCreateScores)
		}

		// 统计路由（需要认证）
		statRoutes := v1.Group("/statistics")
		statRoutes.Use(JWTMiddleware(db))
		{
			statController := NewStatisticController(db)
			statRoutes.GET("/class/:classId", statController.GetClassStatistics)
			statRoutes.GET("/student/:studentId", statController.GetStudentStatistics)
			statRoutes.GET("/assignment/:assignmentId", statController.GetAssignmentStatistics)
		}

		// 分享路由
		shareRoutes := v1.Group("/shares")
		{
			shareController := NewShareController(db)
			shareRoutes.POST("", JWTMiddleware(db), shareController.CreateShare)       // 创建分享需要认证
			shareRoutes.GET("/:code", shareController.GetShareContent)                 // 获取分享内容无需认证
			shareRoutes.GET("", JWTMiddleware(db), shareController.GetShareList)       // 获取分享记录需要认证
			shareRoutes.DELETE("/:id", JWTMiddleware(db), shareController.DeleteShare) // 删除分享需要认证
		}
	}
}
