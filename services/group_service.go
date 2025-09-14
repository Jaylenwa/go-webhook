package services

import (
	"errors"
	"fmt"

	"go-webhook/database"
	"go-webhook/models"
)

// GroupService 群组服务
type GroupService struct{}

// NewGroupService 创建群组服务实例
func NewGroupService() *GroupService {
	return &GroupService{}
}

// CreateGroup 创建群组
func (s *GroupService) CreateGroup(tenantID, createdBy uint, name, description string, isPrivate bool) (*models.Group, error) {
	if name == "" {
		return nil, errors.New("group name is required")
	}

	// 检查租户是否存在
	tenantService := NewTenantService()
	if _, err := tenantService.GetTenantByID(tenantID); err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	// 检查创建者是否存在
	userService := NewUserService()
	if _, err := userService.GetUserByID(createdBy); err != nil {
		return nil, fmt.Errorf("creator not found: %w", err)
	}

	group := &models.Group{
		TenantID:    tenantID,
		Name:        name,
		Description: description,
		IsPrivate:   isPrivate,
		CreatedBy:   createdBy,
	}

	if err := database.DB.Create(group).Error; err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	// 将创建者添加为群组所有者
	if err := s.AddMember(group.ID, createdBy, "user", "owner"); err != nil {
		// 如果添加成员失败，删除群组
		database.DB.Delete(group)
		return nil, fmt.Errorf("failed to add creator as owner: %w", err)
	}

	return group, nil
}

// GetGroupByID 根据ID获取群组
func (s *GroupService) GetGroupByID(id uint) (*models.Group, error) {
	var group models.Group
	if err := database.DB.Preload("Tenant").Preload("Creator").First(&group, id).Error; err != nil {
		return nil, fmt.Errorf("group not found: %w", err)
	}

	return &group, nil
}

// ListGroupsByTenant 根据租户获取群组列表
func (s *GroupService) ListGroupsByTenant(tenantID uint, page, pageSize int) ([]models.Group, int64, error) {
	var groups []models.Group
	var total int64

	// 获取总数
	if err := database.DB.Model(&models.Group{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count groups: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := database.DB.Where("tenant_id = ?", tenantID).Offset(offset).Limit(pageSize).Find(&groups).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list groups: %w", err)
	}

	return groups, total, nil
}

// UpdateGroup 更新群组
func (s *GroupService) UpdateGroup(id uint, name, description string, isPrivate *bool) (*models.Group, error) {
	group, err := s.GetGroupByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		group.Name = name
	}

	if description != "" {
		group.Description = description
	}

	if isPrivate != nil {
		group.IsPrivate = *isPrivate
	}

	if err := database.DB.Save(group).Error; err != nil {
		return nil, fmt.Errorf("failed to update group: %w", err)
	}

	return group, nil
}

// DeleteGroup 删除群组
func (s *GroupService) DeleteGroup(id uint) error {
	// 检查群组是否存在
	if _, err := s.GetGroupByID(id); err != nil {
		return err
	}

	// 检查是否有关联数据
	var count int64

	// 检查群组成员
	if err := database.DB.Model(&models.GroupMember{}).Where("group_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check group members: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete group with existing members")
	}

	// 检查机器人
	if err := database.DB.Model(&models.Bot{}).Where("group_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check bots: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete group with existing bots")
	}

	// 检查消息
	if err := database.DB.Model(&models.Message{}).Where("group_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check messages: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete group with existing messages")
	}

	// 软删除群组
	if err := database.DB.Delete(&models.Group{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}

	return nil
}

// AddMember 添加群组成员
func (s *GroupService) AddMember(groupID, memberID uint, memberType, role string) error {
	// 检查群组是否存在
	if _, err := s.GetGroupByID(groupID); err != nil {
		return err
	}

	// 检查成员是否已存在
	var existingMember models.GroupMember
	if err := database.DB.Where("group_id = ? AND member_id = ? AND member_type = ?", groupID, memberID, memberType).First(&existingMember).Error; err == nil {
		return errors.New("member already exists in this group")
	}

	// 设置默认角色
	if role == "" {
		role = "member"
	}

	member := &models.GroupMember{
		GroupID:    groupID,
		MemberID:   memberID,
		MemberType: memberType,
		Role:       role,
	}

	if err := database.DB.Create(member).Error; err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	return nil
}

// RemoveMember 移除群组成员
func (s *GroupService) RemoveMember(groupID, memberID uint, memberType string) error {
	if err := database.DB.Where("group_id = ? AND member_id = ? AND member_type = ?", groupID, memberID, memberType).Delete(&models.GroupMember{}).Error; err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	return nil
}

// UpdateMemberRole 更新成员角色
func (s *GroupService) UpdateMemberRole(groupID, memberID uint, memberType, role string) error {
	if err := database.DB.Model(&models.GroupMember{}).
		Where("group_id = ? AND member_id = ? AND member_type = ?", groupID, memberID, memberType).
		Update("role", role).Error; err != nil {
		return fmt.Errorf("failed to update member role: %w", err)
	}

	return nil
}

// GetGroupMembers 获取群组成员列表
func (s *GroupService) GetGroupMembers(groupID uint) ([]models.GroupMember, error) {
	var members []models.GroupMember

	if err := database.DB.Where("group_id = ?", groupID).
		Preload("Member").
		Preload("Bot").
		Find(&members).Error; err != nil {
		return nil, fmt.Errorf("failed to get group members: %w", err)
	}

	return members, nil
}

// GetGroupBots 获取群组内的机器人
func (s *GroupService) GetGroupBots(groupID uint) ([]models.Bot, error) {
	var bots []models.Bot

	if err := database.DB.Where("group_id = ?", groupID).Find(&bots).Error; err != nil {
		return nil, fmt.Errorf("failed to get group bots: %w", err)
	}

	return bots, nil
}

// IsMember 检查指定类型的成员是否在群组中
func (s *GroupService) IsMember(groupID, memberID uint, memberType string) (bool, error) {
	var count int64

	if err := database.DB.Model(&models.GroupMember{}).
		Where("group_id = ? AND member_id = ? AND member_type = ?", groupID, memberID, memberType).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check membership: %w", err)
	}

	return count > 0, nil
}

// GetMemberRole 获取成员在群组中的角色
func (s *GroupService) GetMemberRole(groupID, memberID uint, memberType string) (string, error) {
	var member models.GroupMember

	if err := database.DB.Where("group_id = ? AND member_id = ? AND member_type = ?", groupID, memberID, memberType).First(&member).Error; err != nil {
		return "", fmt.Errorf("member not found: %w", err)
	}

	return member.Role, nil
}
