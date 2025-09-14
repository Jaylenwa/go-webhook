# Go Webhook 前端管理系统

这是一个基于 React + TypeScript + Ant Design 的现代化前端管理系统。

## 功能特性

- 🏗️ **多租户管理**：支持租户的创建、编辑、删除和统计
- 👥 **群组管理**：群组创建、成员管理、权限控制
- 🤖 **机器人管理**：机器人配置、Token管理、权限设置
- 💬 **消息管理**：消息查看、搜索、统计
- 🔗 **Webhook管理**：Webhook接收记录、状态监控
- 📊 **数据可视化**：系统统计、实时数据展示
- 🔐 **权限控制**：基于角色的访问控制
- 📱 **响应式设计**：支持多设备访问

## 技术栈

- **前端框架**：React 18 + TypeScript
- **UI组件库**：Ant Design 5
- **路由管理**：React Router 6
- **HTTP客户端**：Axios
- **构建工具**：Webpack 5
- **开发服务器**：Webpack Dev Server

## 快速开始

### 安装依赖

```bash
npm install
```

### 开发模式

```bash
npm run dev
```

### 生产构建

```bash
npm run build
```

### 启动开发服务器

```bash
npm start
```

## 项目结构

```
src/
├── components/          # 通用组件
│   └── Layout/         # 布局组件
├── pages/              # 页面组件
│   ├── Login.tsx       # 登录页面
│   ├── Dashboard.tsx   # 控制台
│   ├── TenantList.tsx  # 租户列表
│   └── ...             # 其他页面
├── services/           # API服务
│   ├── api.ts          # 基础API配置
│   ├── authService.ts  # 认证服务
│   ├── tenantService.ts # 租户服务
│   └── ...             # 其他服务
├── types/              # TypeScript类型定义
├── utils/              # 工具函数
├── hooks/              # 自定义Hooks
├── App.tsx             # 主应用组件
└── index.tsx           # 应用入口
```

## 页面说明

### 1. 登录页面 (`/login`)
- 用户身份验证
- 支持邮箱密码登录
- 自动跳转和状态管理

### 2. 控制台 (`/dashboard`)
- 系统概览统计
- 最近消息展示
- 快速操作入口

### 3. 租户管理 (`/tenants`)
- 租户列表查看
- 租户创建和编辑
- 租户统计信息

### 4. 群组管理 (`/groups`)
- 群组列表管理
- 成员添加和移除
- 权限角色设置

### 5. 机器人管理 (`/bots`)
- 机器人配置
- Token和Secret管理
- 权限和状态控制

### 6. 消息管理 (`/messages`)
- 消息列表查看
- 消息搜索功能
- 消息统计分析

### 7. Webhook管理 (`/webhooks`)
- 接收记录查看
- 状态监控
- 重试机制

## 开发指南

### 添加新页面

1. 在 `src/pages/` 目录下创建页面组件
2. 在 `src/App.tsx` 中添加路由配置
3. 在 `src/components/Layout/MainLayout.tsx` 中添加菜单项

### 添加新服务

1. 在 `src/services/` 目录下创建服务文件
2. 在 `src/services/index.ts` 中导出服务
3. 在页面组件中使用服务

### 样式定制

- 使用 Ant Design 的主题系统
- 支持 CSS Modules 和 Styled Components
- 响应式设计支持

## 部署说明

### 构建生产版本

```bash
npm run build
```

构建完成后，`dist` 目录包含所有静态文件。

### 部署到服务器

将 `dist` 目录中的文件部署到 Web 服务器即可。

## 注意事项

1. **API地址配置**：确保 `src/services/api.ts` 中的 API 地址配置正确
2. **跨域问题**：开发时可能需要配置代理
3. **环境变量**：生产环境建议使用环境变量配置 API 地址

## 贡献指南

1. Fork 项目
2. 创建功能分支
3. 提交代码
4. 创建 Pull Request

## 许可证

ISC License
