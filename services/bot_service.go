package services

import (
	"errors"
	"fmt"

	"go-webhook/database"
	"go-webhook/models"
	"go-webhook/utils"
)

// BotService 机器人服务
type BotService struct{}

// NewBotService 创建机器人服务实例
func NewBotService() *BotService {
	return &BotService{}
}

// CreateBot 创建机器人
func (s *BotService) CreateBot(tenantID, groupID uint, name, description string, permissions map[string]interface{}) (*models.Bot, error) {
	if name == "" {
		return nil, errors.New("bot name is required")
	}

	// 检查租户是否存在
	tenantService := NewTenantService()
	if _, err := tenantService.GetTenantByID(tenantID); err != nil {
		return nil, fmt.Errorf("tenant not found: %w", err)
	}

	// 检查群组是否存在
	groupService := NewGroupService()
	if _, err := groupService.GetGroupByID(groupID); err != nil {
		return nil, fmt.Errorf("group not found: %w", err)
	}

	// 生成唯一的Token和Secret
	token := utils.GenerateToken()
	secret := utils.GenerateSecret()

	// 设置默认权限
	if permissions == nil {
		permissions = map[string]interface{}{
			"send_message": true,
			"read_message": true,
		}
	}

	bot := &models.Bot{
		TenantID:    tenantID,
		GroupID:     groupID,
		Name:        name,
		Description: description,
		Token:       token,
		Secret:      secret,
		Status:      1, // 默认启用
		Permissions: models.JSON(permissions),
	}

	if err := database.DB.Create(bot).Error; err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	// 将机器人添加为群组成员
	if err := groupService.AddMember(groupID, bot.ID, "bot", "member"); err != nil {
		// 如果添加成员失败，删除机器人
		database.DB.Delete(bot)
		return nil, fmt.Errorf("failed to add bot to group: %w", err)
	}

	return bot, nil
}

// GetBotByID 根据ID获取机器人
func (s *BotService) GetBotByID(id uint) (*models.Bot, error) {
	var bot models.Bot
	if err := database.DB.Preload("Tenant").Preload("Group").First(&bot, id).Error; err != nil {
		return nil, fmt.Errorf("bot not found: %w", err)
	}

	return &bot, nil
}

// GetBotByToken 根据Token获取机器人
func (s *BotService) GetBotByToken(token string) (*models.Bot, error) {
	var bot models.Bot
	if err := database.DB.Where("token = ?", token).First(&bot).Error; err != nil {
		return nil, fmt.Errorf("bot not found: %w", err)
	}

	return &bot, nil
}

// ListBotsByGroup 根据群组获取机器人列表
func (s *BotService) ListBotsByGroup(groupID uint) ([]models.Bot, error) {
	var bots []models.Bot

	if err := database.DB.Where("group_id = ?", groupID).Find(&bots).Error; err != nil {
		return nil, fmt.Errorf("failed to list bots: %w", err)
	}

	return bots, nil
}

// ListBotsByTenant 根据租户获取机器人列表
func (s *BotService) ListBotsByTenant(tenantID uint, page, pageSize int) ([]models.Bot, int64, error) {
	var bots []models.Bot
	var total int64

	// 获取总数
	if err := database.DB.Model(&models.Bot{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count bots: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := database.DB.Where("tenant_id = ?", tenantID).Offset(offset).Limit(pageSize).Find(&bots).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list bots: %w", err)
	}

	return bots, total, nil
}

// UpdateBot 更新机器人
func (s *BotService) UpdateBot(id uint, name, description string, permissions map[string]interface{}, status *int) (*models.Bot, error) {
	bot, err := s.GetBotByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		bot.Name = name
	}

	if description != "" {
		bot.Description = description
	}

	if permissions != nil {
		bot.Permissions = models.JSON(permissions)
	}

	if status != nil {
		bot.Status = *status
	}

	if err := database.DB.Save(bot).Error; err != nil {
		return nil, fmt.Errorf("failed to update bot: %w", err)
	}

	return bot, nil
}

// DeleteBot 删除机器人
func (s *BotService) DeleteBot(id uint) error {
	// 检查机器人是否存在
	_, err := s.GetBotByID(id)
	if err != nil {
		return err
	}

	// 检查是否有关联数据
	var count int64

	// 检查群组成员关系
	if err := database.DB.Model(&models.GroupMember{}).Where("member_id = ? AND member_type = 'bot'", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check group members: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete bot with existing group memberships")
	}

	// 检查消息
	if err := database.DB.Model(&models.Message{}).Where("sender_id = ? AND sender_type = 'bot'", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check messages: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete bot with existing messages")
	}

	// 检查Webhook记录
	if err := database.DB.Model(&models.WebhookReceipt{}).Where("bot_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check webhook receipts: %w", err)
	}
	if count > 0 {
		return errors.New("cannot delete bot with existing webhook receipts")
	}

	// 软删除机器人
	if err := database.DB.Delete(&models.Bot{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete bot: %w", err)
	}

	return nil
}

// RegenerateSecret 重新生成机器人Secret
func (s *BotService) RegenerateSecret(id uint) (*models.Bot, error) {
	bot, err := s.GetBotByID(id)
	if err != nil {
		return nil, err
	}

	// 生成新的Secret
	bot.Secret = utils.GenerateSecret()

	if err := database.DB.Save(bot).Error; err != nil {
		return nil, fmt.Errorf("failed to regenerate secret: %w", err)
	}

	return bot, nil
}

// RegenerateToken 重新生成机器人Token
func (s *BotService) RegenerateToken(id uint) (*models.Bot, error) {
	bot, err := s.GetBotByID(id)
	if err != nil {
		return nil, err
	}

	// 生成新的Token
	bot.Token = utils.GenerateToken()

	if err := database.DB.Save(bot).Error; err != nil {
		return nil, fmt.Errorf("failed to regenerate token: %w", err)
	}

	return bot, nil
}

// EnableBot 启用机器人
func (s *BotService) EnableBot(id uint) error {
	if err := database.DB.Model(&models.Bot{}).Where("id = ?", id).Update("status", 1).Error; err != nil {
		return fmt.Errorf("failed to enable bot: %w", err)
	}

	return nil
}

// DisableBot 禁用机器人
func (s *BotService) DisableBot(id uint) error {
	if err := database.DB.Model(&models.Bot{}).Where("id = ?", id).Update("status", 0).Error; err != nil {
		return fmt.Errorf("failed to disable bot: %w", err)
	}

	return nil
}

// CheckPermission 检查机器人权限
func (s *BotService) CheckPermission(botID uint, permission string) (bool, error) {
	bot, err := s.GetBotByID(botID)
	if err != nil {
		return false, err
	}

	if bot.Status == 0 {
		return false, errors.New("bot is disabled")
	}

	// 检查权限
	if perm, exists := bot.Permissions[permission]; exists {
		if enabled, ok := perm.(bool); ok {
			return enabled, nil
		}
	}

	return false, nil
}

// GetWebhookURL 获取机器人的Webhook URL
func (s *BotService) GetWebhookURL(bot *models.Bot, baseURL string) string {
	return fmt.Sprintf("%s/bot/webhook/%s", baseURL, bot.Token)
}
