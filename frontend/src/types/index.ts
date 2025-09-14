// 基础响应类型
export interface ApiResponse<T = any> {
  success: boolean;
  message?: string;
  data?: T;
  error?: string;
}

// 分页响应类型
export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
}

// 租户类型
export interface Tenant {
  id: number;
  name: string;
  created_at: string;
  updated_at: string;
}

// 用户类型
export interface User {
  id: number;
  tenant_id: number;
  name: string;
  email: string;
  status: number;
  created_at: string;
  updated_at: string;
}

// 群组类型
export interface Group {
  id: number;
  tenant_id: number;
  name: string;
  description: string;
  is_private: boolean;
  created_by: number;
  created_at: string;
  updated_at: string;
}

// 群组成员类型
export interface GroupMember {
  id: number;
  group_id: number;
  member_id: number;
  member_type: string;
  role: string;
  created_at: string;
  updated_at: string;
}

// 机器人类型
export interface Bot {
  id: number;
  tenant_id: number;
  group_id: number;
  name: string;
  description: string;
  token: string;
  secret: string;
  status: number;
  permissions: Record<string, any>;
  created_at: string;
  updated_at: string;
}

// 消息类型
export interface Message {
  id: number;
  tenant_id: number;
  group_id: number;
  sender_id: number;
  sender_type: string;
  msg_type: string;
  content: Record<string, any>;
  metadata: Record<string, any>;
  dedupe_key: string;
  created_at: string;
  updated_at: string;
}

// Webhook接收记录类型
export interface WebhookReceipt {
  id: number;
  tenant_id: number;
  bot_id: number;
  request_id: string;
  request_headers: Record<string, any>;
  request_body: Record<string, any>;
  signature: string;
  timestamp: number;
  status: string;
  error: string;
  retry_count: number;
  next_retry_at: string;
  created_at: string;
  updated_at: string;
}

// 登录请求类型
export interface LoginRequest {
  email: string;
  password: string;
}

// 登录响应类型
export interface LoginResponse {
  success: boolean;
  data: {
    token: string;
    user: User;
  };
  message?: string;
}

// 创建租户请求类型
export interface CreateTenantRequest {
  name: string;
}

// 创建用户请求类型
export interface CreateUserRequest {
  tenant_id: number;
  name: string;
  email: string;
}

// 创建群组请求类型
export interface CreateGroupRequest {
  tenant_id: number;
  name: string;
  description: string;
  is_private: boolean;
  created_by: number;
}

// 创建机器人请求类型
export interface CreateBotRequest {
  tenant_id: number;
  group_id: number;
  name: string;
  description: string;
  permissions: Record<string, any>;
}

// 创建消息请求类型
export interface CreateMessageRequest {
  tenant_id: number;
  group_id: number;
  sender_id: number;
  sender_type: string;
  msg_type: string;
  content: Record<string, any>;
  metadata: Record<string, any>;
  dedupe_key: string;
}
