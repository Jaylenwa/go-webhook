package controllers

import (
	"net/http"
	"strconv"
	"time"

	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// MessageController 消息控制器
type MessageController struct {
	messageService *services.MessageService
}

// NewMessageController 创建消息控制器实例
func NewMessageController() *MessageController {
	return &MessageController{
		messageService: services.NewMessageService(),
	}
}

// CreateMessage 创建消息
func (c *MessageController) CreateMessage(ctx *gin.Context) {
	var request struct {
		TenantID   uint                   `json:"tenant_id" binding:"required"`
		GroupID    uint                   `json:"group_id" binding:"required"`
		SenderID   uint                   `json:"sender_id" binding:"required"`
		SenderType string                 `json:"sender_type" binding:"required"`
		MsgType    string                 `json:"msg_type" binding:"required"`
		Content    map[string]interface{} `json:"content" binding:"required"`
		Metadata   map[string]interface{} `json:"metadata"`
		DedupeKey  string                 `json:"dedupe_key"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	message, err := c.messageService.CreateMessage(
		request.TenantID,
		request.GroupID,
		request.SenderID,
		request.SenderType,
		request.MsgType,
		request.Content,
		request.Metadata,
		request.DedupeKey,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create message",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    message,
	})
}

// GetMessage 获取消息信息
func (c *MessageController) GetMessage(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid message ID",
			"message": "Message ID must be a valid number",
		})
		return
	}

	message, err := c.messageService.GetMessageByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":   "Message not found",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    message,
	})
}

// ListMessages 获取消息列表
func (c *MessageController) ListMessages(ctx *gin.Context) {
	tenantIDStr := ctx.Query("tenant_id")
	groupIDStr := ctx.Query("group_id")

	if tenantIDStr == "" && groupIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Tenant ID or Group ID is required",
			"message": "Either tenant_id or group_id must be provided as query parameter",
		})
		return
	}

	pageStr := ctx.DefaultQuery("page", "1")
	pageSizeStr := ctx.DefaultQuery("page_size", "10")
	msgType := ctx.Query("msg_type")
	startTimeStr := ctx.Query("start_time")
	endTimeStr := ctx.Query("end_time")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var startTime, endTime *time.Time
	if startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = &t
		}
	}
	if endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = &t
		}
	}

	var messages interface{}
	var total int64
	var err2 error

	if tenantIDStr != "" {
		tenantID, err := strconv.ParseUint(tenantIDStr, 10, 32)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid tenant ID",
				"message": "Tenant ID must be a valid number",
			})
			return
		}
		messages, total, err2 = c.messageService.ListMessagesByTenant(uint(tenantID), page, pageSize, msgType, startTime, endTime)
	} else {
		groupID, err := strconv.ParseUint(groupIDStr, 10, 32)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid group ID",
				"message": "Group ID must be a valid number",
			})
			return
		}
		messages, total, err2 = c.messageService.ListMessagesByGroup(uint(groupID), page, pageSize, msgType, startTime, endTime)
	}

	if err2 != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list messages",
			"message": err2.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"messages": messages,
			"pagination": gin.H{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// DeleteMessage 删除消息
func (c *MessageController) DeleteMessage(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid message ID",
			"message": "Message ID must be a valid number",
		})
		return
	}

	if err := c.messageService.DeleteMessage(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to delete message",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Message deleted successfully",
	})
}

// SearchMessages 搜索消息
func (c *MessageController) SearchMessages(ctx *gin.Context) {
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

	query := ctx.Query("q")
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

	messages, total, err := c.messageService.SearchMessages(uint(tenantID), query, page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to search messages",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"messages": messages,
			"pagination": gin.H{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// GetMessageStats 获取消息统计信息
func (c *MessageController) GetMessageStats(ctx *gin.Context) {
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

	startTimeStr := ctx.Query("start_time")
	endTimeStr := ctx.Query("end_time")

	var startTime, endTime *time.Time
	if startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = &t
		}
	}
	if endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = &t
		}
	}

	stats, err := c.messageService.GetMessageStats(uint(tenantID), startTime, endTime)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get message stats",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}
