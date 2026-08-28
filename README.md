# TodoShow

类似 TAPD 的轻量协作待办系统：项目空间、需求 / 任务 / 缺陷、迭代、看板、成员与评论。

- 后端：Go + Gin + GORM + SQLite
- 前端：Vue 3 + Vite + Pinia
- 鉴权：JWT

## 功能

- 注册 / 登录
- 项目创建、切换、成员邀请（负责人 / 管理员 / 成员）
- 需求、任务、缺陷的列表筛选、创建、编辑、删除、评论
- 迭代规划与完成率
- 看板拖拽改状态（未开始 / 进行中 / 测试中 / 已完成）
- 工作台统计

## 启动

需要本机已安装 Go 1.21+ 和 Node.js 18+。请开两个终端：

**1. 启动后端**

```bash
cd backend
go mod tidy
go run .
```

API 地址：http://localhost:8080

**2. 启动前端**

```bash
cd frontend
npm install
npm run dev
```

浏览器打开：http://localhost:5173

演示账号：`admin` / `admin123`  
另外还有 `zhangsan` / `123456`、`lisi` / `123456`。首次启动会自动写入示例项目「示例产品」。

## 目录

```
backend/     Go API（SQLite 文件在 backend/data/todoshow.db）
frontend/    Vue 工作台
```
