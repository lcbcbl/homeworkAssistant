# Web前端服务 README

## 项目简介
这是作业批改系统的Web前端服务，基于React开发，提供作业管理和批改界面。

## 技术栈
- **框架**: React 18+
- **UI组件库**: Ant Design
- **网络请求**: Axios
- **路由**: React Router

## 目录结构
```
web/
├── src/
│   ├── pages/           # 页面组件
│   │   ├── Login.jsx               # 登录页面
│   │   ├── ClassList.jsx           # 班级列表
│   │   ├── ClassDetail.jsx         # 班级详情
│   │   ├── AssignmentGrading.jsx   # 作业批改
│   │   ├── Statistics.jsx          # 统计分析
│   │   └── Share.jsx               # 分享页面
│   ├── services/        # API服务
│   │   ├── api.js                  # API基础配置
│   │   ├── authService.js          # 认证服务
│   │   ├── classService.js         # 班级服务
│   │   ├── studentService.js       # 学生服务
│   │   ├── assignmentService.js    # 作业服务
│   │   ├── scoreService.js         # 评分服务
│   │   ├── statisticService.js     # 统计服务
│   │   └── shareService.js         # 分享服务
│   ├── App.jsx          # 应用入口组件
│   ├── main.jsx         # 渲染入口
│   └── index.css        # 全局样式
├── index.html           # HTML模板
└── README.md            # 项目说明
```

## 初始化项目

由于项目尚未初始化，需要先创建React项目：

1. 确保已安装Node.js 16+和npm
2. 在web目录下初始化React项目：
   ```bash
   cd web
   npm create vite@latest . -- --template react
   ```
3. 安装依赖：
   ```bash
   npm install
   ```
4. 安装所需的依赖包：
   ```bash
   npm install antd axios react-router-dom
   ```

## 启动方式

### 本地开发
1. 确保已完成项目初始化和依赖安装
2. 启动开发服务器：
   ```bash
   npm run dev
   ```
3. 访问 `http://localhost:5173` 查看应用

## 调试方式

### 使用Chrome调试
1. 启动开发服务器
2. 在Chrome浏览器中打开应用
3. 按F12打开开发者工具
4. 在Sources面板中找到源代码进行调试

### 使用VS Code调试
1. 在VS Code中打开web目录
2. 安装Chrome调试插件 "Debugger for Chrome"
3. 配置 `launch.json` 文件：
   ```json
   {
       "version": "0.2.0",
       "configurations": [
           {
               "name": "Debug Web App",
               "type": "chrome",
               "request": "launch",
               "url": "http://localhost:5173",
               "webRoot": "${workspaceFolder}",
               "sourceMaps": true
           }
       ]
   }
   ```
4. 点击调试按钮开始调试

## 构建和部署

### 构建生产版本
1. 构建应用：
   ```bash
   npm run build
   ```
2. 构建产物将生成在 `dist/` 目录下

### 预览生产版本
```bash
npm run preview
```

### 部署方式

#### Nginx部署
1. 将构建产物 `dist/` 目录上传到服务器
2. 配置Nginx：
   ```nginx
   server {
       listen 80;
       server_name your-domain.com;
       
       location / {
           root /path/to/dist;
           index index.html;
           try_files $uri $uri/ /index.html;
       }
       
       # API代理
       location /api {
           proxy_pass http://localhost:8080;
           proxy_http_version 1.1;
           proxy_set_header Upgrade $http_upgrade;
           proxy_set_header Connection 'upgrade';
           proxy_set_header Host $host;
           proxy_cache_bypass $http_upgrade;
       }
   }
   ```
3. 重启Nginx：
   ```bash
   systemctl restart nginx
   ```

## 开发规范

### 组件命名
- 组件文件使用 PascalCase 命名（如 `Login.jsx`）
- 组件名与文件名保持一致
- 页面组件放在 `pages/` 目录

### API调用
- 所有API调用放在 `services/` 目录下
- 使用 Axios 封装API请求
- 统一处理错误和响应格式

## 常见问题

### 项目初始化失败
- 确保已安装最新版本的Node.js和npm
- 检查网络连接
- 尝试使用yarn替代npm

### 依赖安装失败
- 清理npm缓存：`npm cache clean --force`
- 重新安装依赖：`npm install`

### 开发服务器启动失败
- 确保端口5173未被占用
- 检查依赖是否安装成功

### API请求失败
- 确保后端服务已启动
- 检查API基础URL配置
- 检查浏览器控制台的网络请求

## 浏览器支持
- Chrome (最新版本)
- Firefox (最新版本)
- Safari (最新版本)
- Edge (最新版本)

## 许可证

MIT License