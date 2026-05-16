# 省级中学生综合素质评价管理平台

省级教育主管部门主导的综合素质评价管理系统，支持全省数百所学校、百万级学生、亿级评价记录的高并发场景。

## 技术栈

- **后端**: Go 1.21 + Gin 框架
- **ORM**: GORM
- **数据库**: PostgreSQL 14（主从架构）
- **缓存**: Redis Cluster（6节点）
- **消息队列**: RabbitMQ
- **权限**: Casdoor（可选）
- **存储**: 本地存储 / MinIO

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                        Nginx 负载均衡                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐           │
│  │  App-1  │ │  App-2  │ │  App-3  │ │  App-4  │           │
│  └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘           │
│       │           │           │           │                 │
│  ┌────┴───────────┴───────────┴───────────┴────┐           │
│  │              消息队列 (RabbitMQ)              │           │
│  └─────────────────────────────────────────────┘           │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐                  │
│  │ PostgreSQL 主库  │  │ Redis Cluster   │                  │
│  │ (读写分离)       │  │ (6节点)         │                  │
│  ├─────────────────┤  └─────────────────┘                  │
│  │ PostgreSQL 从库1 │                                       │
│  ├─────────────────┤                                       │
│  │ PostgreSQL 从库2 │                                       │
│  └─────────────────┘                                       │
└─────────────────────────────────────────────────────────────┘
```

## 功能特性

### 多级权限体系
- 省级管理员：全省数据管理、指标配置、终审
- 市级/区县级管理员：辖区数据查看、审核
- 学校管理员：校内管理、初审
- 班主任：班级管理、评语撰写
- 学生：自评提交、材料上传

### 四级审核流程
```
学生自评 → 班主任审核 → 学校审核 → 区县审核 → 市级审核 → 省级终审
```

### 毕业评语自动生成
- 提取学生三年评价关键词
- 基于模板自动生成评语草稿
- 班主任可编辑后提交审核

### 高并发支持
- 数据库读写分离（1主2从）
- 评价记录按学生ID哈希分表
- Redis Cluster 缓存热点数据
- RabbitMQ 异步处理评价提交
- 分布式限流（令牌桶算法）

## 快速开始

### Docker Compose（开发环境）

```bash
# 克隆项目
git clone <repository-url>
cd provincial-eval-system

# 启动服务
docker-compose up -d

# 等待服务启动（约30秒）
# 初始化测试数据
bash scripts/seed.sh
# 或 Windows:
.\scripts\seed.ps1

# 访问系统
# http://localhost:8080
```

### 本地开发

```bash
# 1. 安装依赖
go mod tidy

# 2. 启动 PostgreSQL 和 Redis

# 3. 初始化数据库
psql -U postgres -d provincial_eval -f migrations/001_init.sql
psql -U postgres -d provincial_eval -f migrations/002_seed_data.sql

# 4. 设置环境变量
export DATABASE_URL="host=localhost user=postgres password=postgres dbname=provincial_eval port=5432 sslmode=disable"
export REDIS_ADDR="localhost:6379"

# 5. 运行
go run main.go

# 6. 初始化测试数据
bash scripts/seed.sh
```

## 测试账号

| 角色 | 用户名 | 密码 | 说明 |
|------|--------|------|------|
| 省级管理员 | admin | 123456 | 全省管理 |
| 市级管理员 | city_admin | 123456 | 市级管理 |
| 区县管理员 | district_admin | 123456 | 区县管理 |
| 学校管理员 | school_admin | 123456 | 学校管理 |
| 班主任 | teacher | 123456 | 班级管理 |
| 学生 | student001-005 | 123456 | 学生用户 |

## API 接口

### 认证
- `POST /api/login` - 用户登录
- `POST /api/logout` - 退出登录
- `POST /api/refresh-token` - 刷新令牌
- `POST /api/change-password` - 修改密码

### 省级管理员
- `GET/POST /api/admin/users` - 用户管理
- `GET/POST /api/admin/organizations` - 组织管理
- `GET/POST /api/admin/indicators` - 指标管理
- `GET /api/admin/stats/province` - 全省统计

### 学校管理员
- `GET /api/school/classes` - 班级管理
- `GET/PUT /api/school/audit` - 评价审核
- `GET /api/school/stats` - 学校统计

### 班主任
- `GET /api/teacher/students` - 班级学生
- `PUT /api/teacher/evaluation/:id/audit` - 审核评价
- `POST /api/teacher/comment` - 撰写评语
- `POST /api/teacher/graduate/draft` - 生成毕业评语

### 学生
- `POST /api/student/evaluation` - 提交评价
- `GET /api/student/evaluation` - 我的评价
- `GET /api/student/graduate/my` - 毕业评语

## 项目结构

```
provincial-eval-system/
├── main.go                    # 主入口
├── go.mod                     # Go模块
├── config/                    # 配置文件
│   ├── config.go
│   └── config.yaml
├── models/                    # 数据模型
│   ├── database.go
│   ├── organization.go
│   ├── user.go
│   ├── evaluation.go
│   ├── comment.go
│   └── system.go
├── handlers/                  # API处理器
│   ├── auth.go
│   ├── evaluation.go
│   ├── audit.go
│   ├── graduate.go
│   ├── admin.go
│   └── stats.go
├── services/                  # 业务逻辑
│   ├── mq.go
│   ├── evaluation.go
│   ├── graduate.go
│   └── stats.go
├── middleware/                # 中间件
│   ├── auth.go
│   ├── ratelimit.go
│   ├── audit.go
│   └── cache.go
├── migrations/                # 数据库迁移
│   ├── 001_init.sql
│   └── 002_seed_data.sql
├── web/                       # 前端
│   ├── templates/
│   └── static/
├── scripts/                   # 脚本
├── docker/                    # Docker配置
├── docs/                      # 文档
├── Dockerfile
├── docker-compose.yml
├── docker-compose.prod.yml
└── Makefile
```

## 文档

- [使用说明书](docs/使用说明书.md)
- [部署手册](docs/部署手册.md)
- [数据字典](docs/数据字典.md)

## 许可证

AGPL-3.0 License

本项目采用 GNU Affero 通用公共许可证 v3.0 授权。任何基于本项目的修改版本、衍生作品或网络服务，都必须以相同的 AGPL-3.0 协议开源。详见 [LICENSE](LICENSE) 文件。
