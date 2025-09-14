package services

import (
	"errors"
	"fmt"

	"go-webhook/database"
	"go-webhook/models"
)

// TenantService 租户服务
type TenantService struct{}

// NewTenantService 创建租户服务实例
func NewTenantService() *TenantService {
	return &TenantService{}
}

// CreateTenant 创建租户
func (s *TenantService) CreateTenant(name string) (*models.Tenant, error) {
	if name == "" {
		return nil, errors.New("tenant name is required")
	}

	// 检查租户名是否已存在
	var existingTenant models.Tenant
	if err := database.DB.Where("name = ?", name).First(&existingTenant).Error; err == nil {
		return nil, errors.New("tenant name already exists")
	}

	tenant := &models.Tenant{
		Name: name,
	}

	if err := database.DB.Create(tenant).Error; err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	return tenant, nil
}

// GetTenantByID 根据ID获取租户
func (s *TenantService) GetTenantByID(id uint) (*models.Tenant, error) {
	var tenant models.Tenant
	if err := database.DB.First(&tenant, id).Error; err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	return &tenant, nil
}

// GetTenantByName 根据名称获取租户
func (s *TenantService) GetTenantByName(name string) (*models.Tenant, error) {
	var tenant models.Tenant
	if err := database.DB.Where("name = ?", name).First(&tenant).Error; err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	return &tenant, nil
}

// ListTenants 获取租户列表
func (s *TenantService) ListTenants(page, pageSize int) ([]models.Tenant, int64, error) {
	var tenants []models.Tenant
	var total int64

	// 获取总数
	if err := database.DB.Model(&models.Tenant{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count tenants: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := database.DB.Offset(offset).Limit(pageSize).Find(&tenants).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list tenants: %w", err)
	}

	return tenants, total, nil
}

// UpdateTenant 更新租户
func (s *TenantService) UpdateTenant(id uint, name string) (*models.Tenant, error) {
	tenant, err := s.GetTenantByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		// 检查新名称是否与其他租户冲突
		var existingTenant models.Tenant
		if err := database.DB.Where("name = ? AND id != ?", name, id).First(&existingTenant).Error; err == nil {
			return nil, errors.New("tenant name already exists")
		}
		tenant.Name = name
	}

	if err := database.DB.Save(tenant).Error; err != nil {
		return nil, fmt.Errorf("failed to update tenant: %w", err)
	}

	return tenant, nil
}

// DeleteTenant 删除租户
func (s *TenantService) DeleteTenant(id uint) error {
	// 检查租户是否存在
	if _, err := s.GetTenantByID(id); err != nil {
		return err
	}

	// 检查是否有关联数据
	var count int64

	// 检查用户
	if err := database.DB.Model(&models.User{}).Where("tenant_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check users: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete tenant with existing users")
	}

	// 检查群组
	if err := database.DB.Model(&models.Group{}).Where("tenant_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check groups: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete tenant with existing groups")
	}

	// 检查机器人
	if err := database.DB.Model(&models.Bot{}).Where("tenant_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check bots: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete tenant with existing bots")
	}

	// 软删除租户
	if err := database.DB.Delete(&models.Tenant{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete tenant: %w", err)
	}

	return nil
}

// GetTenantStats 获取租户统计信息
func (s *TenantService) GetTenantStats(id uint) (map[string]interface{}, error) {
	// 检查租户是否存在
	if _, err := s.GetTenantByID(id); err != nil {
		return nil, err
	}

	stats := make(map[string]interface{})

	// 统计用户数量
	var userCount int64
	if err := database.DB.Model(&models.User{}).Where("tenant_id = ?", id).Count(&userCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}
	stats["user_count"] = userCount

	// 统计群组数量
	var groupCount int64
	if err := database.DB.Model(&models.Group{}).Where("tenant_id = ?", id).Count(&groupCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count groups: %w", err)
	}
	stats["group_count"] = groupCount

	// 统计机器人数量
	var botCount int64
	if err := database.DB.Model(&models.Bot{}).Where("tenant_id = ?", id).Count(&botCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count bots: %w", err)
	}
	stats["bot_count"] = botCount

	// 统计消息数量
	var messageCount int64
	if err := database.DB.Model(&models.Message{}).Where("tenant_id = ?", id).Count(&messageCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count messages: %w", err)
	}
	stats["message_count"] = messageCount

	return stats, nil
}
