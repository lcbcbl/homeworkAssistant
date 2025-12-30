# 后端服务 README

## 项目简介
这是作业批改系统的后端服务，基于Go语言开发，使用Gin框架和GORM ORM，提供RESTful API接口。

## 技术栈
- **编程语言**: Go 1.20+
- **Web框架**: Gin 1.9+
- **ORM**: GORM 2.0+
- **数据库**: MySQL 8.0
- **认证**: JWT
- **部署**: Docker

## 目录结构
```
backend/
├── api/                 # API接口定义和控制器
├── config/              # 配置文件
├── models/              # 数据模型
├── migrate/             # 数据库迁移工具
├── main.go              # 入口文件
├── go.mod               # 依赖管理
└── go.sum               # 依赖校验
```

## 配置说明

### 环境变量
配置可通过环境变量设置，默认值在 `config/config.go` 中定义：

| 环境变量 | 描述 | 默认值 |
|---------|------|--------|
| SERVER_PORT | 服务器端口 | 8080 |
| DB_HOST | 数据库主机 | 129.28.60.155 |
| DB_PORT | 数据库端口 | 3306 |
| DB_USER | 数据库用户名 | root |
| DB_PASSWORD | 数据库密码 | ABCabc123! |
| DB_NAME | 数据库名称 | homework |
| JWT_SECRET | JWT密钥 | your-secret-key |
| JWT_EXPIRES_IN | JWT过期时间（秒） | 3600 |

## 启动方式

### 本地开发
1. 确保已安装Go 1.20+和MySQL 8.0
2. 安装依赖：
   ```bash
   go mod tidy
   ```
3. 运行服务：
   ```bash
   go run main.go
   ```
4. 服务将在 `http://localhost:8080` 启动

### 数据库迁移
如果需要单独运行数据库迁移：
```bash
# 在migrate目录下运行
cd migrate
# 构建迁移工具
go build -o migrate
# 运行迁移
./migrate
```

## 调试方式

### 使用VS Code调试
1. 在VS Code中打开backend目录
2. 配置 `launch.json` 文件：
   ```json
   {
       "version": "0.2.0",
       "configurations": [
           {
               "name": "Debug Backend",
               "type": "go",
               "request": "launch",
               "mode": "auto",
               "program": "${workspaceFolder}/main.go",
               "env": {
                   "DB_HOST": "129.28.60.155",
                   "DB_PORT": "3306",
                   "DB_USER": "root",
                   "DB_PASSWORD": "ABCabc123!",
                   "DB_NAME": "homework"
               }
           }
       ]
   }
   ```
3. 点击调试按钮开始调试

## 部署方式

### Docker部署
1. 确保已安装Docker和Docker Compose
2. 在项目根目录下创建 `docker-compose.yml` 文件：
   ```yaml
   version: '3'
   
   services:
     backend:
       build: ./backend
       ports:
         - "8080:8080"
       environment:
         - DB_HOST=mysql
         - DB_PORT=3306
         - DB_USER=root
         - DB_PASSWORD=ABCabc123!
         - DB_NAME=homework
       depends_on:
         - mysql
       restart: unless-stopped
     
     mysql:
       image: mysql:8.0
       ports:
         - "3306:3306"
       environment:
         - MYSQL_ROOT_PASSWORD=ABCabc123!
         - MYSQL_DATABASE=homework
       volumes:
         - mysql-data:/var/lib/mysql
       restart: unless-stopped
   
   volumes:
     mysql-data:
   ```
3. 启动服务：
   ```bash
docker-compose up -d
   ```

### 手动部署
1. 构建可执行文件：
   ```bash
   go build -o homework-assistant
   ```
2. 将构建好的可执行文件和配置文件上传到服务器
3. 运行服务：
   ```bash
   ./homework-assistant
   ```

## API文档

API文档可通过Swagger生成，访问：
```
http://localhost:8080/swagger/index.html
```

## 健康检查

服务提供健康检查端点：
```
GET /api/v1/health
```

## 日志

服务日志默认输出到控制台，可配置输出到文件。

## 常见问题

### 数据库连接失败
- 检查数据库主机、端口、用户名和密码是否正确
- 确保MySQL服务正在运行
- 确保数据库用户有正确的权限

### 端口被占用
- 更改SERVER_PORT环境变量

### 依赖安装失败
- 运行 `go mod tidy` 重新安装依赖
- 检查网络连接

## 开发规范

1. 代码风格遵循Go标准
2. 使用GORM进行数据库操作
3. API返回统一格式
4. 错误处理统一
5. 新增功能时，同步更新API文档