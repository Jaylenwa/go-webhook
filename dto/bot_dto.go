package dto

import "time"

// CreateBotRequest 创建机器人请求
type CreateBotRequest struct {
	TenantID    uint                   `json:"tenant_id" binding:"required"`
	GroupID     uint                   `json:"group_id" binding:"required"`
	Name        string                 `json:"name" binding:"required,min=1,max=128"`
	Description string                 `json:"description" binding:"max=500"`
	Permissions map[string]interface{} `json:"permissions"`
}

// UpdateBotRequest 更新机器人请求
type UpdateBotRequest struct {
	Name        *string                 `json:"name" binding:"omitempty,min=1,max=128"`
	Description *string                 `json:"description" binding:"omitempty,max=500"`
	Permissions *map[string]interface{} `json:"permissions"`
	Status      *int                    `json:"status" binding:"omitempty,oneof=0 1"`
}

// BotResponse 机器人响应
type BotResponse struct {
	ID          uint                   `json:"id"`
	TenantID    uint                   `json:"tenant_id"`
	GroupID     uint                   `json:"group_id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Token       string                 `json:"token"`
	Status      int                    `json:"status"`
	Permissions map[string]interface{} `json:"permissions"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	// 不暴露Secret字段
}

// BotListResponse 机器人列表响应
type BotListResponse struct {
	Bots       []BotResponse `json:"bots"`
	Pagination Pagination    `json:"pagination"`
}

// BotWebhookURLResponse 机器人Webhook URL响应
type BotWebhookURLResponse struct {
	BotID      uint   `json:"bot_id"`
	WebhookURL string `json:"webhook_url"`
}

// BotRegenerateResponse 机器人重新生成响应
type BotRegenerateResponse struct {
	BotID   uint   `json:"bot_id"`
	Token   string `json:"token,omitempty"`
	Secret  string `json:"secret,omitempty"`
	Message string `json:"message"`
}
