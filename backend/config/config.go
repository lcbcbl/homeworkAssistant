package config

import (
	"log"
	"os"
	"strconv"
)

// Config 应用配置结构体
type Config struct {
	// 服务器配置
	ServerPort string

	// 数据库配置
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	// JWT配置
	JWTSecret    string
	JWTExpiresIn int

	// Redis配置（可选）
	RedisHost string
	RedisPort string
}

// AppConfig 全局配置实例
var AppConfig Config

// LoadConfig 加载配置
func LoadConfig() {
	// 从环境变量加载配置，如果不存在则使用默认值
	AppConfig = Config{
		// 服务器配置
		ServerPort: getEnv("SERVER_PORT", "8080"),

		// 数据库配置
		DBHost:     getEnv("DB_HOST", "129.28.60.155"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "ABCabc123!"),
		DBName:     getEnv("DB_NAME", "homework"),

		// JWT配置
		JWTSecret:    getEnv("JWT_SECRET", "your-secret-key"),
		JWTExpiresIn: getEnvAsInt("JWT_EXPIRES_IN", 3600),

		// Redis配置
		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnv("REDIS_PORT", "6379"),
	}

	log.Println("Configuration loaded successfully")
}

// 从环境变量获取字符串值，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// 从环境变量获取整数值，如果不存在或转换失败则返回默认值
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Failed to parse %s as integer, using default value: %v", key, err)
		return defaultValue
	}

	return value
}
