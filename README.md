# 项目百分比由Cursor生成！！

# Go Webhook 消息协作系统

一个具备"群组（Group/Channel）+ 机器人（Bot）+ Webhook"的消息协作基础设施，支持多租户、可水平扩展、具备可观测性与合规的生产级方案。

## 功能特性

### 🔹 核心功能
- **多租户管理**: 支持多组织/租户隔离
- **群组管理**: 创建、编辑、删除群组，成员管理
- **机器人管理**: 创建、配置、启停机器人
- **Webhook接口**: 机器人专属Webhook，支持签名校验
- **消息系统**: 支持多种消息类型，消息去重，时间线管理
- **权限控制**: 基于角色的访问控制
- **审计日志**: 完整的操作记录和Webhook调用日志

### 🔹 消息类型支持
- 文本消息
- 富文本消息
- 卡片消息（结构化JSON）
- 图片/文件（可扩展）

### 🔹 技术特性
- 消息幂等性（避免重复投递）
- 签名验证（HMAC-SHA256）
- 重试机制（指数退避策略）
- 死信队列处理
- 实时消息分发
- 高性能数据库设计（PostgreSQL + JSONB）

## 技术架构

### 技术栈
- **后端**: Go 1.21+
- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL
- **缓存**: Redis
- **认证**: JWT
- **日志**: Logrus

### 系统架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   外部系统      │    │   Webhook      │    │   消息系统      │
│                │───▶│   接收器       │───▶│                │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   机器人管理     │    │   群组管理      │
                       │                │    │                │
                       └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │   租户管理      │    │   用户管理      │
                       │                │    │                │
                       └─────────────────┘    └─────────────────┘
```

## 快速开始

### 环境要求
- Go 1.21+
- PostgreSQL 12+
- Redis 6+ (可选)

### 安装步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd go-webhook
```

2. **安装依赖**
```bash
go mod download
```

3. **配置数据库**
```bash
# 创建PostgreSQL数据库
createdb webhook_db

# 配置数据库连接
cp config/config.yaml.example config/config.yaml
# 编辑config/config.yaml文件，设置数据库连接信息
```

4. **运行项目**
```bash
go run main.go
```

### 配置说明

配置文件 `config/config.yaml` 包含以下配置项：

```yaml
server:
  port: 8080
  host: "0.0.0.0"
  mode: "debug"

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "password"
  dbname: "webhook_db"

redis:
  host: "localhost"
  port: 6379

jwt:
  secret: "your-secret-key"
  expire_time: 24
```

## API 接口

### 认证接口
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/register` - 用户注册
- `POST /api/v1/auth/refresh` - 刷新Token

### 租户管理
- `POST /api/v1/tenants` - 创建租户
- `GET /api/v1/tenants` - 获取租户列表
- `GET /api/v1/tenants/:id` - 获取租户详情
- `PUT /api/v1/tenants/:id` - 更新租户
- `DELETE /api/v1/tenants/:id` - 删除租户

### 群组管理
- `POST /api/v1/groups` - 创建群组
- `GET /api/v1/groups` - 获取群组列表
- `GET /api/v1/groups/:id` - 获取群组详情
- `PUT /api/v1/groups/:id` - 更新群组
- `DELETE /api/v1/groups/:id` - 删除群组

### 机器人管理
- `POST /api/v1/bots` - 创建机器人
- `GET /api/v1/bots` - 获取机器人列表
- `GET /api/v1/bots/:id` - 获取机器人详情
- `PUT /api/v1/bots/:id` - 更新机器人
- `DELETE /api/v1/bots/:id` - 删除机器人

### Webhook接口
- `POST /bot/webhook/:token` - 接收Webhook消息
- `GET /api/v1/webhooks/receipts/:bot_id` - 获取Webhook记录
- `POST /api/v1/webhooks/retry/:receipt_id` - 重试失败的Webhook

## Webhook使用示例

### 发送Webhook消息

```bash
curl -X POST "http://localhost:8080/bot/webhook/YOUR_BOT_TOKEN" \
  -H "Content-Type: application/json" \
  -H "X-Signature: YOUR_SIGNATURE" \
  -H "X-Timestamp: $(date +%s)000" \
  -d '{
    "msg_type": "text",
    "content": {
      "text": "Hello from external system!"
    },
    "metadata": {
      "source": "monitoring-system",
      "severity": "info"
    }
  }'
```

### 生成签名

```python
import hmac
import hashlib
import time

def generate_signature(secret, timestamp, body):
    message = f"{timestamp}.{body}"
    signature = hmac.new(
        secret.encode('utf-8'),
        message.encode('utf-8'),
        hashlib.sha256
    ).hexdigest()
    return signature

# 使用示例
secret = "your_bot_secret"
timestamp = int(time.time() * 1000)
body = '{"msg_type": "text", "content": {"text": "Hello"}}'
signature = generate_signature(secret, timestamp, body)
```

## 部署说明

### Docker部署

1. **构建镜像**
```bash
docker build -t go-webhook .
```

2. **运行容器**
```bash
docker run -d \
  --name go-webhook \
  -p 8080:8080 \
  -e DATABASE_HOST=your_db_host \
  -e DATABASE_PASSWORD=your_db_password \
  go-webhook
```

### 生产环境配置

- 设置适当的日志级别
- 配置数据库连接池
- 启用HTTPS
- 配置反向代理（Nginx）
- 设置监控和告警

## 开发指南

### 项目结构
```
go-webhook/
├── config/          # 配置管理
├── controllers/     # HTTP控制器
├── database/        # 数据库连接和迁移
├── middleware/      # HTTP中间件
├── models/          # 数据模型
├── redis/           # Redis连接
├── routes/          # 路由配置
├── services/        # 业务逻辑服务
├── utils/           # 工具函数
├── main.go          # 主程序入口
├── go.mod           # Go模块文件
└── README.md        # 项目文档
```

### 添加新功能

1. 在 `models/` 中定义数据模型
2. 在 `services/` 中实现业务逻辑
3. 在 `controllers/` 中创建HTTP接口
4. 在 `routes/` 中配置路由
5. 添加相应的测试用例

### 测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./services

# 运行测试并显示覆盖率
go test -cover ./...
```

## 监控和运维

### 健康检查
- `GET /health` - 服务健康状态

### 日志
- 结构化日志输出
- 支持JSON和文本格式
- 可配置日志级别和输出目标

### 指标
- Webhook调用次数
- 消息处理延迟
- 错误率和重试次数

## 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 联系方式

如有问题或建议，请通过以下方式联系：

- 提交 Issue
- 发送邮件
- 参与讨论

---

**注意**: 这是一个生产级的Webhook消息协作系统，请在生产环境中谨慎配置安全参数，如JWT密钥、数据库密码等。
