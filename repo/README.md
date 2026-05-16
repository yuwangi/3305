# 守护进程管理系统 (Pure Backend - Daemon Manager)

这是一个跨平台的守护进程管理系统，支持通过 Cron 表达式配置应用的自动启动和退出。虽然包含管理 UI（用于满足设计要求），但核心逻辑完全由后端 API 驱动。

## 🛠 技术栈
- **Backend**: Go 1.25+ (Alpine) + Gin + GORM + SQLite
- **Automation**: 基于 `robfig/cron/v3` 的调度引擎
- **Manager Logic**: 协程安全的多进程控制逻辑

## 🚀 启动指南
执行以下命令启动 Docker 环境（后台运行）：
```bash
docker compose up --build -d
```

## 🧪 后端 API 功能测试 (核心)

我们提供了一个自动化测试脚本 `test_api.sh`，可一键验证所有后端功能。

### 1. 运行自动化测试
```bash
./test_api.sh
```

### 2. 手动测试用例 (Curl)

**获取所有进程:**
```bash
curl http://localhost:8207/api/processes
```

**添加进程:**
```bash
curl -X POST http://localhost:8207/api/processes \
  -H "Content-Type: application/json" \
  -d '{"name": "Check", "command": "echo", "args": "hello"}'
```

**启动进程 (ID 为 1):**
```bash
curl -X POST http://localhost:8207/api/processes/1/start
```

**停止进程:**
```bash
curl -X POST http://localhost:8207/api/processes/1/stop
```

## 🔗 服务地址
- **后端 API**: [http://localhost:8207/api](http://localhost:8207/api)
- **管理 UI (Dashboard)**: [http://localhost:3207](http://localhost:3207)

## 🐳 注意事项
- 进程在后端容器内部运行。
- 删除操作包含 UI 确认逻辑（见 UI 界面）。
- 表单提交在后端有严格的 Data Validation。

---

## 🐳 注意事项
- 本项目在 Docker 中运行时，管理的进程均在后端容器内部运行。
- 数据持久化存储在 Docker Volume `daemon-data` 中。
