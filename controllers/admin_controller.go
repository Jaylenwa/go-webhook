package controllers

import (
	"net/http"
	"time"

	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// AdminController 管理控制器
type AdminController struct {
	tenantService  *services.TenantService
	userService    *services.UserService
	groupService   *services.GroupService
	botService     *services.BotService
	messageService *services.MessageService
}

// NewAdminController 创建管理控制器实例
func NewAdminController() *AdminController {
	return &AdminController{
		tenantService:  services.NewTenantService(),
		userService:    services.NewUserService(),
		groupService:   services.NewGroupService(),
		botService:     services.NewBotService(),
		messageService: services.NewMessageService(),
	}
}

// GetDashboard 获取管理后台仪表板数据
func (c *AdminController) GetDashboard(ctx *gin.Context) {
	// 获取系统概览数据
	tenants, _, err := c.tenantService.ListTenants(1, 1000)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get dashboard data",
			"message": err.Error(),
		})
		return
	}

	// 统计总租户数
	totalTenants := len(tenants)

	// 统计总用户数
	var totalUsers int64
	for _, tenant := range tenants {
		users, _, err := c.userService.ListUsersByTenant(tenant.ID, 1, 1000)
		if err == nil {
			totalUsers += int64(len(users))
		}
	}

	// 统计总群组数
	var totalGroups int64
	for _, tenant := range tenants {
		groups, _, err := c.groupService.ListGroupsByTenant(tenant.ID, 1, 1000)
		if err == nil {
			totalGroups += int64(len(groups))
		}
	}

	// 统计总机器人数
	var totalBots int64
	for _, tenant := range tenants {
		bots, _, err := c.botService.ListBotsByTenant(tenant.ID, 1, 1000)
		if err == nil {
			totalBots += int64(len(bots))
		}
	}

	// 统计总消息数
	var totalMessages int64
	for _, tenant := range tenants {
		stats, err := c.messageService.GetMessageStats(tenant.ID, nil, nil)
		if err == nil {
			if totalCount, ok := stats["total_count"].(int64); ok {
				totalMessages += totalCount
			}
		}
	}

	// 获取最近7天的消息趋势
	now := time.Now()

	var dailyMessages []gin.H
	for i := 6; i >= 0; i-- {
		date := now.AddDate(0, 0, -i)
		startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		endOfDay := startOfDay.Add(24 * time.Hour)

		var dayTotal int64
		for _, tenant := range tenants {
			stats, err := c.messageService.GetMessageStats(tenant.ID, &startOfDay, &endOfDay)
			if err == nil {
				if totalCount, ok := stats["total_count"].(int64); ok {
					dayTotal += totalCount
				}
			}
		}

		dailyMessages = append(dailyMessages, gin.H{
			"date":  startOfDay.Format("2006-01-02"),
			"count": dayTotal,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"overview": gin.H{
				"total_tenants":  totalTenants,
				"total_users":    totalUsers,
				"total_groups":   totalGroups,
				"total_bots":     totalBots,
				"total_messages": totalMessages,
			},
			"trends": gin.H{
				"daily_messages": dailyMessages,
			},
			"last_updated": now.Format(time.RFC3339),
		},
	})
}

// GetLogs 获取系统日志
func (c *AdminController) GetLogs(ctx *gin.Context) {
	// 这里应该实现日志查询功能
	// 暂时返回模拟数据
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"logs": []gin.H{
				{
					"timestamp": time.Now().Format(time.RFC3339),
					"level":     "INFO",
					"message":   "System started successfully",
					"service":   "go-webhook",
				},
				{
					"timestamp": time.Now().Add(-time.Minute).Format(time.RFC3339),
					"level":     "INFO",
					"message":   "Database connection established",
					"service":   "database",
				},
			},
		},
		"message": "Logs retrieved successfully",
	})
}

// GetMetrics 获取系统指标
func (c *AdminController) GetMetrics(ctx *gin.Context) {
	// 这里应该实现系统指标收集功能
	// 暂时返回模拟数据
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"system": gin.H{
				"cpu_usage":    "15.2%",
				"memory_usage": "45.8%",
				"disk_usage":   "23.1%",
				"uptime":       "2h 15m 30s",
			},
			"application": gin.H{
				"goroutines":          "12",
				"heap_alloc":          "8.5 MB",
				"heap_sys":            "15.2 MB",
				"requests_per_second": "45.2",
			},
			"database": gin.H{
				"connections":    "5",
				"query_time":     "2.3ms",
				"cache_hit_rate": "87.5%",
			},
			"last_updated": time.Now().Format(time.RFC3339),
		},
		"message": "Metrics retrieved successfully",
	})
}
