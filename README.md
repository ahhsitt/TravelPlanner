# TravelPlanner - AI智能旅行助手

基于Go后端（使用HelloAgents框架）和Vue 3前端构建的智能旅行规划应用。系统采用多智能体架构生成个性化旅行行程。

## 功能特性

- **多智能体系统**: 专门的AI智能体分别负责景点搜索、天气查询、酒店推荐和行程规划
- **MCP协议集成**: 使用Model Context Protocol与高德地图集成，获取实时POI和天气数据
- **交互式地图**: 集成高德地图JavaScript API，可视化展示旅行路线
- **个性化计划**: 可自定义交通方式、住宿偏好和兴趣爱好

## 项目结构

```
TravelPlanner/
├── backend/                 # Go后端（HelloAgents框架）
│   ├── cmd/server/         # 应用入口
│   ├── internal/
│   │   ├── api/            # HTTP处理器和路由
│   │   ├── agents/         # 多智能体编排
│   │   ├── config/         # 配置管理
│   │   ├── models/         # 请求/响应结构体
│   │   └── services/       # LLM服务封装
│   ├── go.mod
│   ├── Makefile
│   └── .env.example
├── frontend/               # Vue 3 + TypeScript前端
│   ├── src/
│   │   ├── views/          # 页面组件
│   │   ├── services/       # API客户端
│   │   ├── router/         # Vue Router配置
│   │   └── types/          # TypeScript类型定义
│   ├── package.json
│   └── .env.example
└── README.md
```

## 环境要求

- Go 1.24+
- Node.js 18+
- Python 3.10+（用于MCP服务器）
- 高德地图API密钥（用于地图和POI服务）
- OpenAI API密钥（或兼容的LLM API）

## 快速开始

### 1. 克隆并配置

```bash
cd TravelPlanner

# 后端配置
cp backend/.env.example backend/.env
# 编辑 backend/.env 填写API密钥

# 前端配置
cp frontend/.env.example frontend/.env
# 编辑 frontend/.env 填写高德JS API密钥
```

### 2. 安装MCP服务器

后端使用高德地图MCP服务器获取实时数据：

```bash
# 通过uvx安装（推荐）
pip install uvx
uvx amap-mcp-server  # 由后端自动调用
```

### 3. 启动后端

```bash
cd backend
make deps    # 下载依赖
make run     # 在:8000端口启动服务
```

### 4. 启动前端

```bash
cd frontend
npm install
npm run dev  # 在:5173端口启动开发服务器
```

## 环境变量

### 后端 (.env)

| 变量 | 说明 |
|------|------|
| `PORT` | 服务端口（默认：8000） |
| `LLM_API_KEY` | OpenAI或兼容API的密钥 |
| `LLM_BASE_URL` | API基础URL（可选） |
| `LLM_MODEL` | 模型名称（默认：gpt-4） |
| `AMAP_API_KEY` | 高德Web服务API密钥 |

### 前端 (.env)

| 变量 | 说明 |
|------|------|
| `VITE_API_BASE_URL` | 后端API地址 |
| `VITE_AMAP_KEY` | 高德JavaScript API密钥 |
| `VITE_AMAP_SECURITY_CODE` | 高德安全密钥 |

## API接口

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/health` | 健康检查 |
| `POST` | `/api/trip/plan` | 生成旅行计划 |
| `GET` | `/api/poi/search` | 搜索POI |
| `GET` | `/api/map/weather` | 获取天气预报 |
| `POST` | `/api/map/route` | 获取路线信息 |

## 智能体系统

旅行规划使用四个专门的智能体：

1. **景点搜索Agent**: 根据用户偏好搜索目的地景点
2. **天气查询Agent**: 查询旅行日期的天气预报
3. **酒店推荐Agent**: 根据预算推荐合适的住宿
4. **行程规划Agent**: 整合所有数据生成完整的行程安排

## 技术栈

- **后端**: Go, Gin, HelloAgents Go框架
- **前端**: Vue 3, TypeScript, Vite, Ant Design Vue
- **地图**: 高德地图JavaScript API
- **AI**: HelloAgents多智能体框架 + MCP协议

## Docker部署

详细的部署指南请参考 [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)。

### 快速启动

```bash
# 配置环境变量
cp .env.example .env
# 编辑 .env 填写 API 密钥

# 构建并启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

服务启动后：
- 前端：http://localhost:3000
- 后端 API：http://localhost:8000

### 日志管理

```bash
# 查看后端日志
docker logs travel-planner-backend

# 启用 DEBUG 模式
LOG_LEVEL=DEBUG docker-compose up -d
```

## 许可证

MIT
