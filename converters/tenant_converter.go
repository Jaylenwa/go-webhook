package converters

import (
	"go-webhook/dto"
	"go-webhook/models"
)

// TenantToResponse 将模型转换为响应DTO
func TenantToResponse(tenant *models.Tenant) *dto.TenantResponse {
	if tenant == nil {
		return nil
	}

	return &dto.TenantResponse{
		ID:        tenant.ID,
		Name:      tenant.Name,
		CreatedAt: tenant.CreatedAt,
		UpdatedAt: tenant.UpdatedAt,
	}
}

// TenantsToResponseList 将模型列表转换为响应DTO列表
func TenantsToResponseList(tenants []models.Tenant) []dto.TenantResponse {
	if tenants == nil {
		return nil
	}

	responses := make([]dto.TenantResponse, len(tenants))
	for i, tenant := range tenants {
		responses[i] = *TenantToResponse(&tenant)
	}

	return responses
}

// CreateTenantRequestToModel 将创建请求DTO转换为模型
func CreateTenantRequestToModel(req *dto.CreateTenantRequest) *models.Tenant {
	if req == nil {
		return nil
	}

	return &models.Tenant{
		Name: req.Name,
	}
}

// UpdateTenantRequestToModel 将更新请求DTO转换为模型更新字段
func UpdateTenantRequestToModel(req *dto.UpdateTenantRequest, tenant *models.Tenant) {
	if req == nil || tenant == nil {
		return
	}

	if req.Name != nil {
		tenant.Name = *req.Name
	}
}

// TenantStatsToResponse 将租户统计转换为响应DTO
func TenantStatsToResponse(tenantID uint, stats map[string]interface{}) *dto.TenantStatsResponse {
	response := &dto.TenantStatsResponse{
		TenantID: tenantID,
	}

	// 从统计数据中提取各个计数
	if userCount, ok := stats["user_count"].(int64); ok {
		response.UserCount = userCount
	}
	if groupCount, ok := stats["group_count"].(int64); ok {
		response.GroupCount = groupCount
	}
	if botCount, ok := stats["bot_count"].(int64); ok {
		response.BotCount = botCount
	}
	if messageCount, ok := stats["message_count"].(int64); ok {
		response.MessageCount = messageCount
	}

	return response
}
