package migrate

import (
	"log"

	"homework-assistant/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Migrate 执行数据库迁移
func Migrate() {
	// 数据库连接配置
	dsn := "root:password@tcp(localhost:3306)/homework?charset=utf8mb4&parseTime=True&loc=Local"

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 自动迁移表结构
	log.Println("Auto migrating database tables...")
	err = db.AutoMigrate(
		&models.User{},
		&models.Class{},
		&models.ClassTeacherRel{},
		&models.Student{},
		&models.Assignment{},
		&models.Score{},
		&models.Share{},
	)

	if err != nil {
		log.Fatalf("Failed to auto migrate tables: %v", err)
	}

	log.Println("Database migration completed successfully")
}
