# 通用后台管理项目

## 目录
- admin-api：后端（Go + Gin + Gorm）
- admin-vue：前端（Vue2 + ElementUI）

## 本地启动

### 后端
1. 复制配置文件：
   - 将 `admin-api/config.example.yaml` 复制为 `admin-api/config.yaml`，并填入数据库/redis 配置
2. 启动：
   - 在 `admin-api` 目录运行 `go run main.go`

### 前端
1. 在 `admin-vue` 目录运行 `npm install`
2. 启动开发服务：`npm run serve`
