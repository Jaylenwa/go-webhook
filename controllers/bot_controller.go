package controllers

import (
	"net/http"
	"strconv"

	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// BotController 机器人控制器
type BotController struct {
	botService *services.BotService
}

// NewBotController 创建机器人控制器实例
func NewBotController() *BotController {
	return &BotController{
		botService: services.NewBotService(),
	}
}

// CreateBot 创建机器人
func (c *BotController) CreateBot(ctx *gin.Context) {
	var request struct {
		TenantID    uint                   `json:"tenant_id" binding:"required"`
		GroupID     uint                   `json:"group_id" binding:"required"`
		Name        string                 `json:"name" binding:"required"`
		Description string                 `json:"description"`
		Permissions map[string]interface{} `json:"permissions"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	bot, err := c.botService.CreateBot(request.TenantID, request.GroupID, request.Name, request.Description, request.Permissions)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create bot",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    bot,
	})
}

// GetBot 获取机器人信息
func (c *BotController) GetBot(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	bot, err := c.botService.GetBotByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":   "Bot not found",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    bot,
	})
}

// ListBots 获取机器人列表
func (c *BotController) ListBots(ctx *gin.Context) {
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

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	var bots interface{}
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
		bots, total, err2 = c.botService.ListBotsByTenant(uint(tenantID), page, pageSize)
	} else {
		groupID, err := strconv.ParseUint(groupIDStr, 10, 32)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid group ID",
				"message": "Group ID must be a valid number",
			})
			return
		}
		groupBots, err2 := c.botService.ListBotsByGroup(uint(groupID))
		if err2 == nil {
			bots = groupBots
			total = int64(len(groupBots))
		}
	}

	if err2 != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list bots",
			"message": err2.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"bots": bots,
			"pagination": gin.H{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// UpdateBot 更新机器人
func (c *BotController) UpdateBot(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	var request struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Permissions map[string]interface{} `json:"permissions"`
		Status      *int                   `json:"status"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	bot, err := c.botService.UpdateBot(uint(id), request.Name, request.Description, request.Permissions, request.Status)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to update bot",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    bot,
	})
}

// DeleteBot 删除机器人
func (c *BotController) DeleteBot(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	if err := c.botService.DeleteBot(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to delete bot",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Bot deleted successfully",
	})
}

// RegenerateSecret 重新生成机器人Secret
func (c *BotController) RegenerateSecret(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	bot, err := c.botService.RegenerateSecret(uint(id))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to regenerate secret",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    bot,
		"message": "Secret regenerated successfully",
	})
}

// RegenerateToken 重新生成机器人Token
func (c *BotController) RegenerateToken(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	bot, err := c.botService.RegenerateToken(uint(id))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to regenerate token",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    bot,
		"message": "Token regenerated successfully",
	})
}

// EnableBot 启用机器人
func (c *BotController) EnableBot(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	if err := c.botService.EnableBot(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to enable bot",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Bot enabled successfully",
	})
}

// DisableBot 禁用机器人
func (c *BotController) DisableBot(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	if err := c.botService.DisableBot(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to disable bot",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Bot disabled successfully",
	})
}
