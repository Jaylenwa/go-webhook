package services

import (
	"errors"
	"fmt"

	"go-webhook/database"
	"go-webhook/models"
)

// UserService 用户服务
type UserService struct{}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
	return &UserService{}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(tenantID uint, name, email string) (*models.User, error) {
	if name == "" || email == "" {
		return nil, errors.New("name and email are required")
	}

	// 检查租户是否存在
	tenantService := NewTenantService()
	if _, err := tenantService.GetTenantByID(tenantID); err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	// 检查邮箱是否已存在
	var existingUser models.User
	if err := database.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errors.New("email already exists")
	}

	user := &models.User{
		TenantID: tenantID,
		Name:     name,
		Email:    email,
		Status:   1, // 默认启用
	}

	if err := database.DB.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	if err := database.DB.Preload("Tenant").First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return &user, nil
}

// ListUsersByTenant 根据租户获取用户列表
func (s *UserService) ListUsersByTenant(tenantID uint, page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// 获取总数
	if err := database.DB.Model(&models.User{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := database.DB.Where("tenant_id = ?", tenantID).Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	return users, total, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id uint, name, email string, status *int) (*models.User, error) {
	user, err := s.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		user.Name = name
	}

	if email != "" && email != user.Email {
		// 检查新邮箱是否与其他用户冲突
		var existingUser models.User
		if err := database.DB.Where("email = ? AND id != ?", email, id).First(&existingUser).Error; err == nil {
			return nil, errors.New("email already exists")
		}
		user.Email = email
	}

	if status != nil {
		user.Status = *status
	}

	if err := database.DB.Save(user).Error; err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	// 检查用户是否存在
	if _, err := s.GetUserByID(id); err != nil {
		return err
	}

	// 检查是否有关联数据
	var count int64

	// 检查群组成员关系
	if err := database.DB.Model(&models.GroupMember{}).Where("member_id = ? AND member_type = 'user'", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check group members: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete user with existing group memberships")
	}

	// 检查消息
	if err := database.DB.Model(&models.Message{}).Where("sender_id = ? AND sender_type = 'user'", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check messages: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete user with existing messages")
	}

	// 软删除用户
	if err := database.DB.Delete(&models.User{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// GetUserGroups 获取用户所属的群组
func (s *UserService) GetUserGroups(userID uint) ([]models.Group, error) {
	var groups []models.Group

	if err := database.DB.Joins("JOIN group_members ON groups.id = group_members.group_id").
		Where("group_members.member_id = ? AND group_members.member_type = 'user'", userID).
		Find(&groups).Error; err != nil {
		return nil, fmt.Errorf("failed to get user groups: %w", err)
	}

	return groups, nil
}

// AddUserToGroup 将用户添加到群组
func (s *UserService) AddUserToGroup(userID, groupID uint, role string) error {
	// 检查用户是否存在
	if _, err := s.GetUserByID(userID); err != nil {
		return err
	}

	// 检查群组是否存在
	groupService := NewGroupService()
	if _, err := groupService.GetGroupByID(groupID); err != nil {
		return err
	}

	// 检查是否已经是群组成员
	var existingMember models.GroupMember
	if err := database.DB.Where("group_id = ? AND member_id = ? AND member_type = 'user'", groupID, userID).First(&existingMember).Error; err == nil {
		return errors.New("user is already a member of this group")
	}

	// 设置默认角色
	if role == "" {
		role = "member"
	}

	member := &models.GroupMember{
		GroupID:    groupID,
		MemberID:   userID,
		MemberType: "user",
		Role:       role,
	}

	if err := database.DB.Create(member).Error; err != nil {
		return fmt.Errorf("failed to add user to group: %w", err)
	}

	return nil
}

// RemoveUserFromGroup 从群组中移除用户
func (s *UserService) RemoveUserFromGroup(userID, groupID uint) error {
	if err := database.DB.Where("group_id = ? AND member_id = ? AND member_type = 'user'", groupID, userID).Delete(&models.GroupMember{}).Error; err != nil {
		return fmt.Errorf("failed to remove user from group: %w", err)
	}

	return nil
}

// UpdateUserRole 更新用户在群组中的角色
func (s *UserService) UpdateUserRole(userID, groupID uint, role string) error {
	if err := database.DB.Model(&models.GroupMember{}).
		Where("group_id = ? AND member_id = ? AND member_type = 'user'", groupID, userID).
		Update("role", role).Error; err != nil {
		return fmt.Errorf("failed to update user role: %w", err)
	}

	return nil
}
