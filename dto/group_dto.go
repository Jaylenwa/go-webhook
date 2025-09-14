package dto

import "time"

// CreateGroupRequest 创建群组请求
type CreateGroupRequest struct {
	TenantID    uint   `json:"tenant_id" binding:"required"`
	CreatedBy   uint   `json:"created_by" binding:"required"`
	Name        string `json:"name" binding:"required,min=1,max=128"`
	Description string `json:"description" binding:"max=500"`
	IsPrivate   bool   `json:"is_private"`
}

// UpdateGroupRequest 更新群组请求
type UpdateGroupRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=500"`
	IsPrivate   *bool   `json:"is_private"`
}

// GroupResponse 群组响应
type GroupResponse struct {
	ID          uint      `json:"id"`
	TenantID    uint      `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsPrivate   bool      `json:"is_private"`
	CreatedBy   uint      `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// GroupListResponse 群组列表响应
type GroupListResponse struct {
	Groups     []GroupResponse `json:"groups"`
	Pagination Pagination      `json:"pagination"`
}

// GroupMemberRequest 群组成员请求
type GroupMemberRequest struct {
	MemberID   uint   `json:"member_id" binding:"required"`
	MemberType string `json:"member_type" binding:"required,oneof=user bot"`
	Role       string `json:"role" binding:"omitempty,oneof=owner admin member"`
}

// UpdateMemberRoleRequest 更新成员角色请求
type UpdateMemberRoleRequest struct {
	MemberType string `json:"member_type" binding:"required,oneof=user bot"`
	Role       string `json:"role" binding:"required,oneof=owner admin member"`
}

// GroupMemberResponse 群组成员响应
type GroupMemberResponse struct {
	ID         uint      `json:"id"`
	GroupID    uint      `json:"group_id"`
	MemberID   uint      `json:"member_id"`
	MemberType string    `json:"member_type"`
	Role       string    `json:"role"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	// 关联信息
	MemberName string `json:"member_name,omitempty"`
}

// GroupMembersResponse 群组成员列表响应
type GroupMembersResponse struct {
	GroupID uint                  `json:"group_id"`
	Members []GroupMemberResponse `json:"members"`
}
