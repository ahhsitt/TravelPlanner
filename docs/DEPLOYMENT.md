# TravelPlanner 部署指南

本文档介绍如何使用 Docker 部署 TravelPlanner 应用，包括镜像构建、推送到仓库和一键部署。

## 目录

- [环境要求](#环境要求)
- [环境变量配置](#环境变量配置)
- [本地开发部署](#本地开发部署)
- [镜像构建](#镜像构建)
- [镜像推送](#镜像推送)
- [一键部署](#一键部署)
- [日志管理](#日志管理)
- [故障排查](#故障排查)

## 环境要求

- Docker 20.10+
- Docker Compose 2.0+
- 高德地图 API Key（Web 服务和 JS API）
- OpenAI API Key（或兼容的 LLM API）

## 环境变量配置

在项目根目录创建 `.env` 文件：

```bash
# 复制示例配置
cp .env.example .env
```

必需的环境变量：

| 变量名 | 说明 | 示例 |
|--------|------|------|
| `AMAP_API_KEY` | 高德 Web 服务 API Key | `your-amap-web-key` |
| `VITE_AMAP_KEY` | 高德 JS API Key | `your-amap-js-key` |
| `VITE_AMAP_SECURITY_CODE` | 高德安全密钥 | `your-security-code` |
| `OPENAI_API_KEY` | OpenAI API Key | `sk-xxx` |

可选的环境变量：

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `LOG_LEVEL` | 日志级别 | `INFO` |
| `OPENAI_BASE_URL` | OpenAI API 地址 | `https://api.openai.com/v1` |
| `OPENAI_MODEL` | 模型名称 | `gpt-4` |
| `UNSPLASH_ACCESS_KEY` | Unsplash API Key | - |

## 本地开发部署

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

服务启动后：
- 前端：http://localhost:3000
- 后端 API：http://localhost:8000
- 健康检查：http://localhost:8000/health

## 镜像构建

### 构建所有镜像

```bash
docker-compose build
```

### 单独构建后端镜像

```bash
docker build -t travel-planner-backend:latest ./backend
```

### 单独构建前端镜像

```bash
# 需要传入构建参数
docker build \
  --build-arg VITE_API_BASE_URL=http://your-backend-url:8000 \
  --build-arg VITE_AMAP_KEY=your-amap-js-key \
  --build-arg VITE_AMAP_SECURITY_CODE=your-security-code \
  -t travel-planner-frontend:latest \
  ./frontend
```

## 镜像推送

### 推送到 Docker Hub

```bash
# 登录 Docker Hub
docker login

# 为镜像打标签
docker tag travel-planner-backend:latest your-username/travel-planner-backend:latest
docker tag travel-planner-frontend:latest your-username/travel-planner-frontend:latest

# 推送镜像
docker push your-username/travel-planner-backend:latest
docker push your-username/travel-planner-frontend:latest
```

### 推送到私有仓库

```bash
# 登录私有仓库
docker login your-registry.example.com

# 为镜像打标签
docker tag travel-planner-backend:latest your-registry.example.com/travel-planner-backend:latest
docker tag travel-planner-frontend:latest your-registry.example.com/travel-planner-frontend:latest

# 推送镜像
docker push your-registry.example.com/travel-planner-backend:latest
docker push your-registry.example.com/travel-planner-frontend:latest
```

## 一键部署

### 使用预构建镜像

创建 `docker-compose.prod.yml`：

```yaml
services:
  backend:
    image: your-username/travel-planner-backend:latest
    container_name: travel-planner-backend
    restart: unless-stopped
    ports:
      - "8000:8000"
    environment:
      - HOST=0.0.0.0
      - PORT=8000
      - DEBUG=false
      - LOG_LEVEL=${LOG_LEVEL:-INFO}
      - CORS_ORIGINS=http://localhost,http://localhost:3000
      - AMAP_API_KEY=${AMAP_API_KEY}
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - OPENAI_BASE_URL=${OPENAI_BASE_URL:-https://api.openai.com/v1}
      - OPENAI_MODEL=${OPENAI_MODEL:-gpt-4}
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8000/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 10s

  frontend:
    image: your-username/travel-planner-frontend:latest
    container_name: travel-planner-frontend
    restart: unless-stopped
    ports:
      - "3000:80"
    depends_on:
      backend:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:80"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 5s
```

部署命令：

```bash
# 拉取最新镜像并启动
docker-compose -f docker-compose.prod.yml pull
docker-compose -f docker-compose.prod.yml up -d
```

## 日志管理

### 容器日志

```bash
# 查看后端日志
docker logs travel-planner-backend

# 实时跟踪日志
docker logs -f travel-planner-backend

# 查看最近100行日志
docker logs --tail 100 travel-planner-backend

# 查看指定时间范围的日志
docker logs --since 1h travel-planner-backend
```

### 日志级别

通过 `LOG_LEVEL` 环境变量控制日志级别：
- `DEBUG`：输出所有日志，包括调试信息
- `INFO`：输出信息、警告和错误（默认）
- `WARN`：仅输出警告和错误
- `ERROR`：仅输出错误

```bash
# 启用 DEBUG 模式
LOG_LEVEL=DEBUG docker-compose up -d
```

### 主机部署日志持久化

如果需要将日志持久化到文件（主机部署场景），设置以下环境变量：

```bash
LOG_FILE=/var/log/travel-planner/app.log
LOG_MAX_SIZE=50      # 单文件最大 50MB
LOG_MAX_BACKUPS=2    # 保留 2 个备份文件
```

## 故障排查

### 服务无法启动

1. 检查环境变量是否配置：
```bash
docker-compose config
```

2. 检查端口是否被占用：
```bash
lsof -i :8000
lsof -i :3000
```

3. 查看容器日志：
```bash
docker-compose logs backend
docker-compose logs frontend
```

### 后端健康检查失败

1. 检查 API Key 是否正确配置
2. 检查网络连接（是否能访问高德 API、OpenAI API）
3. 手动测试健康检查：
```bash
curl http://localhost:8000/health
```

### 前端无法访问后端

1. 检查 `VITE_API_BASE_URL` 配置是否正确
2. 检查 CORS 配置是否包含前端地址
3. 检查后端容器是否正常运行

### 查看容器资源使用

```bash
docker stats travel-planner-backend travel-planner-frontend
```

### 进入容器调试

```bash
# 进入后端容器
docker exec -it travel-planner-backend sh

# 进入前端容器
docker exec -it travel-planner-frontend sh
```
