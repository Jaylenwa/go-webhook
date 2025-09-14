package dto

import "time"

// CreateTenantRequest 创建租户请求
type CreateTenantRequest struct {
	Name string `json:"name" binding:"required,min=1,max=128"`
}

// UpdateTenantRequest 更新租户请求
type UpdateTenantRequest struct {
	Name *string `json:"name" binding:"omitempty,min=1,max=128"`
}

// TenantResponse 租户响应
type TenantResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TenantListResponse 租户列表响应
type TenantListResponse struct {
	Tenants    []TenantResponse `json:"tenants"`
	Pagination Pagination       `json:"pagination"`
}

// Pagination 分页信息
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// TenantStatsResponse 租户统计响应
type TenantStatsResponse struct {
	TenantID     uint  `json:"tenant_id"`
	UserCount    int64 `json:"user_count"`
	GroupCount   int64 `json:"group_count"`
	BotCount     int64 `json:"bot_count"`
	MessageCount int64 `json:"message_count"`
}
