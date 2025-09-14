package controllers

import (
	"net/http"
	"strconv"

	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// GroupController 群组控制器
type GroupController struct {
	groupService *services.GroupService
}

// NewGroupController 创建群组控制器实例
func NewGroupController() *GroupController {
	return &GroupController{
		groupService: services.NewGroupService(),
	}
}

// CreateGroup 创建群组
func (c *GroupController) CreateGroup(ctx *gin.Context) {
	var request struct {
		TenantID    uint   `json:"tenant_id" binding:"required"`
		CreatedBy   uint   `json:"created_by" binding:"required"`
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
		IsPrivate   bool   `json:"is_private"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	group, err := c.groupService.CreateGroup(request.TenantID, request.CreatedBy, request.Name, request.Description, request.IsPrivate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create group",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    group,
	})
}

// GetGroup 获取群组信息
func (c *GroupController) GetGroup(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	group, err := c.groupService.GetGroupByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":   "Group not found",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    group,
	})
}

// ListGroups 获取群组列表
func (c *GroupController) ListGroups(ctx *gin.Context) {
	tenantIDStr := ctx.Query("tenant_id")
	if tenantIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Tenant ID is required",
			"message": "Tenant ID must be provided as query parameter",
		})
		return
	}

	tenantID, err := strconv.ParseUint(tenantIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tenant ID",
			"message": "Tenant ID must be a valid number",
		})
		return
	}

	pageStr := ctx.DefaultQuery("page", "1")
	pageSizeStr := ctx.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	groups, total, err := c.groupService.ListGroupsByTenant(uint(tenantID), page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list groups",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"groups": groups,
			"pagination": gin.H{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// UpdateGroup 更新群组
func (c *GroupController) UpdateGroup(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	var request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		IsPrivate   *bool  `json:"is_private"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	group, err := c.groupService.UpdateGroup(uint(id), request.Name, request.Description, request.IsPrivate)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to update group",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    group,
	})
}

// DeleteGroup 删除群组
func (c *GroupController) DeleteGroup(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	if err := c.groupService.DeleteGroup(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to delete group",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Group deleted successfully",
	})
}

// GetGroupMembers 获取群组成员
func (c *GroupController) GetGroupMembers(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	members, err := c.groupService.GetGroupMembers(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get group members",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    members,
	})
}

// AddMember 添加群组成员
func (c *GroupController) AddMember(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	var request struct {
		MemberID   uint   `json:"member_id" binding:"required"`
		MemberType string `json:"member_type" binding:"required"`
		Role       string `json:"role"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	if err := c.groupService.AddMember(uint(id), request.MemberID, request.MemberType, request.Role); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to add member",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Member added successfully",
	})
}

// RemoveMember 移除群组成员
func (c *GroupController) RemoveMember(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	memberIDStr := ctx.Param("member_id")
	memberID, err := strconv.ParseUint(memberIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid member ID",
			"message": "Member ID must be a valid number",
		})
		return
	}

	memberType := ctx.Query("member_type")
	if memberType == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Member type is required",
			"message": "Member type must be provided as query parameter",
		})
		return
	}

	if err := c.groupService.RemoveMember(uint(id), uint(memberID), memberType); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to remove member",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Member removed successfully",
	})
}

// UpdateMemberRole 更新成员角色
func (c *GroupController) UpdateMemberRole(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid group ID",
			"message": "Group ID must be a valid number",
		})
		return
	}

	memberIDStr := ctx.Param("member_id")
	memberID, err := strconv.ParseUint(memberIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid member ID",
			"message": "Member ID must be a valid number",
		})
		return
	}

	var request struct {
		MemberType string `json:"member_type" binding:"required"`
		Role       string `json:"role" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	if err := c.groupService.UpdateMemberRole(uint(id), uint(memberID), request.MemberType, request.Role); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to update member role",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Member role updated successfully",
	})
}
