package dto

import "time"

// CreateMessageRequest 创建消息请求
type CreateMessageRequest struct {
	TenantID   uint                   `json:"tenant_id" binding:"required"`
	GroupID    uint                   `json:"group_id" binding:"required"`
	SenderID   uint                   `json:"sender_id" binding:"required"`
	SenderType string                 `json:"sender_type" binding:"required,oneof=user bot"`
	MsgType    string                 `json:"msg_type" binding:"required,oneof=text card markdown file"`
	Content    map[string]interface{} `json:"content" binding:"required"`
	Metadata   map[string]interface{} `json:"metadata"`
	DedupeKey  string                 `json:"dedupe_key"`
}

// MessageResponse 消息响应
type MessageResponse struct {
	ID         uint                   `json:"id"`
	TenantID   uint                   `json:"tenant_id"`
	GroupID    uint                   `json:"group_id"`
	SenderID   uint                   `json:"sender_id"`
	SenderType string                 `json:"sender_type"`
	MsgType    string                 `json:"msg_type"`
	Content    map[string]interface{} `json:"content"`
	Metadata   map[string]interface{} `json:"metadata"`
	DedupeKey  string                 `json:"dedupe_key"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
	// 关联信息
	SenderName string `json:"sender_name,omitempty"`
	GroupName  string `json:"group_name,omitempty"`
}

// MessageListResponse 消息列表响应
type MessageListResponse struct {
	Messages   []MessageResponse `json:"messages"`
	Pagination Pagination        `json:"pagination"`
}

// MessageSearchRequest 消息搜索请求
type MessageSearchRequest struct {
	TenantID uint   `json:"tenant_id" binding:"required"`
	Query    string `json:"q" binding:"required"`
	Page     int    `json:"page" binding:"min=1"`
	PageSize int    `json:"page_size" binding:"min=1,max=100"`
}

// MessageStatsResponse 消息统计响应
type MessageStatsResponse struct {
	TenantID    uint                `json:"tenant_id"`
	TotalCount  int64               `json:"total_count"`
	TypeStats   []MessageTypeStat   `json:"type_stats"`
	SenderStats []MessageSenderStat `json:"sender_stats"`
}

// MessageTypeStat 消息类型统计
type MessageTypeStat struct {
	MsgType string `json:"msg_type"`
	Count   int64  `json:"count"`
}

// MessageSenderStat 消息发送者统计
type MessageSenderStat struct {
	SenderType string `json:"sender_type"`
	Count      int64  `json:"count"`
}
