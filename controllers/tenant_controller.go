package controllers

import (
	"net/http"
	"strconv"

	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// TenantController 租户控制器
type TenantController struct {
	tenantService *services.TenantService
}

// NewTenantController 创建租户控制器实例
func NewTenantController() *TenantController {
	return &TenantController{
		tenantService: services.NewTenantService(),
	}
}

// CreateTenant 创建租户
func (c *TenantController) CreateTenant(ctx *gin.Context) {
	var request struct {
		Name string `json:"name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	tenant, err := c.tenantService.CreateTenant(request.Name)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to create tenant",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    tenant,
	})
}

// GetTenant 获取租户信息
func (c *TenantController) GetTenant(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tenant ID",
			"message": "Tenant ID must be a valid number",
		})
		return
	}

	tenant, err := c.tenantService.GetTenantByID(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":   "Tenant not found",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    tenant,
	})
}

// ListTenants 获取租户列表
func (c *TenantController) ListTenants(ctx *gin.Context) {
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

	tenants, total, err := c.tenantService.ListTenants(page, pageSize)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list tenants",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"tenants": tenants,
			"pagination": gin.H{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// UpdateTenant 更新租户
func (c *TenantController) UpdateTenant(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tenant ID",
			"message": "Tenant ID must be a valid number",
		})
		return
	}

	var request struct {
		Name string `json:"name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	tenant, err := c.tenantService.UpdateTenant(uint(id), request.Name)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to update tenant",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    tenant,
	})
}

// DeleteTenant 删除租户
func (c *TenantController) DeleteTenant(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tenant ID",
			"message": "Tenant ID must be a valid number",
		})
		return
	}

	if err := c.tenantService.DeleteTenant(uint(id)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to delete tenant",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Tenant deleted successfully",
	})
}

// GetTenantStats 获取租户统计信息
func (c *TenantController) GetTenantStats(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid tenant ID",
			"message": "Tenant ID must be a valid number",
		})
		return
	}

	stats, err := c.tenantService.GetTenantStats(uint(id))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error":   "Failed to get tenant stats",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}
