package services

import (
	"errors"
	"fmt"
	"time"

	"go-webhook/database"
	"go-webhook/models"
	"go-webhook/utils"
)

// MessageService 消息服务
type MessageService struct{}

// NewMessageService 创建消息服务实例
func NewMessageService() *MessageService {
	return &MessageService{}
}

// CreateMessage 创建消息
func (s *MessageService) CreateMessage(tenantID, groupID, senderID uint, senderType, msgType string, content, metadata map[string]interface{}, dedupeKey string) (*models.Message, error) {
	if msgType == "" {
		return nil, errors.New("message type is required")
	}

	if content == nil {
		return nil, errors.New("message content is required")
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

	// 检查发送者是否存在
	if senderType == "user" {
		userService := NewUserService()
		if _, err := userService.GetUserByID(senderID); err != nil {
			return nil, fmt.Errorf("sender not found: %w", err)
		}
	} else if senderType == "bot" {
		botService := NewBotService()
		if _, err := botService.GetBotByID(senderID); err != nil {
			return nil, fmt.Errorf("sender not found: %w", err)
		}
	} else {
		return nil, errors.New("invalid sender type")
	}

	// 检查发送者是否是群组成员
	isMember, err := groupService.IsMember(groupID, senderID, senderType)
	if err != nil {
		return nil, fmt.Errorf("failed to check membership: %w", err)
	}
	if !isMember {
		return nil, fmt.Errorf("sender (type: %s, id: %d) is not a member of this group", senderType, senderID)
	}

	// 生成去重键
	if dedupeKey == "" {
		dedupeKey = utils.GenerateDedupeKey(tenantID, fmt.Sprintf("%s_%d", senderType, senderID), fmt.Sprintf("%v", content))
	}

	// 检查消息是否重复
	if err := s.checkDuplicateMessage(tenantID, dedupeKey); err != nil {
		return nil, err
	}

	message := &models.Message{
		TenantID:   tenantID,
		GroupID:    groupID,
		SenderID:   senderID,
		SenderType: senderType,
		MsgType:    msgType,
		Content:    models.JSON(content),
		Metadata:   models.JSON(metadata),
		DedupeKey:  dedupeKey,
	}

	if err := database.DB.Create(message).Error; err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	return message, nil
}

// GetMessageByID 根据ID获取消息
func (s *MessageService) GetMessageByID(id uint) (*models.Message, error) {
	var message models.Message
	if err := database.DB.Preload("Tenant").Preload("Group").First(&message, id).Error; err != nil {
		return nil, fmt.Errorf("message not found: %w", err)
	}

	return &message, nil
}

// ListMessagesByGroup 根据群组获取消息列表
func (s *MessageService) ListMessagesByGroup(groupID uint, page, pageSize int, msgType string, startTime, endTime *time.Time) ([]models.Message, int64, error) {
	var messages []models.Message
	var total int64

	query := database.DB.Model(&models.Message{}).Where("group_id = ?", groupID)

	// 按消息类型过滤
	if msgType != "" {
		query = query.Where("msg_type = ?", msgType)
	}

	// 按时间范围过滤
	if startTime != nil {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", endTime)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count messages: %w", err)
	}

	// 分页查询，按时间倒序
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).
		Preload("Tenant").Preload("Group").
		Find(&messages).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list messages: %w", err)
	}

	return messages, total, nil
}

// ListMessagesByTenant 根据租户获取消息列表
func (s *MessageService) ListMessagesByTenant(tenantID uint, page, pageSize int, msgType string, startTime, endTime *time.Time) ([]models.Message, int64, error) {
	var messages []models.Message
	var total int64

	query := database.DB.Model(&models.Message{}).Where("tenant_id = ?", tenantID)

	// 按消息类型过滤
	if msgType != "" {
		query = query.Where("msg_type = ?", msgType)
	}

	// 按时间范围过滤
	if startTime != nil {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", endTime)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count messages: %w", err)
	}

	// 分页查询，按时间倒序
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).
		Preload("Tenant").Preload("Group").
		Find(&messages).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list messages: %w", err)
	}

	return messages, total, nil
}

// SearchMessages 搜索消息
func (s *MessageService) SearchMessages(tenantID uint, query string, page, pageSize int) ([]models.Message, int64, error) {
	var messages []models.Message
	var total int64

	// 使用PostgreSQL的全文搜索功能
	searchQuery := database.DB.Model(&models.Message{}).Where("tenant_id = ?", tenantID)

	if query != "" {
		// 在内容中搜索
		searchQuery = searchQuery.Where("content::text ILIKE ?", "%"+query+"%")
	}

	// 获取总数
	if err := searchQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count messages: %w", err)
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := searchQuery.Order("created_at DESC").Offset(offset).Limit(pageSize).
		Preload("Tenant").Preload("Group").
		Find(&messages).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to search messages: %w", err)
	}

	return messages, total, nil
}

// DeleteMessage 删除消息
func (s *MessageService) DeleteMessage(id uint) error {
	// 检查消息是否存在
	if _, err := s.GetMessageByID(id); err != nil {
		return err
	}

	// 软删除消息
	if err := database.DB.Delete(&models.Message{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}

	return nil
}

// checkDuplicateMessage 检查重复消息
func (s *MessageService) checkDuplicateMessage(tenantID uint, dedupeKey string) error {
	if dedupeKey == "" {
		return nil
	}

	var count int64
	if err := database.DB.Model(&models.Message{}).Where("tenant_id = ? AND dedupe_key = ?", tenantID, dedupeKey).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check duplicate message: %w", err)
	}

	if count > 0 {
		return errors.New("duplicate message detected")
	}

	return nil
}

// GetMessageStats 获取消息统计信息
func (s *MessageService) GetMessageStats(tenantID uint, startTime, endTime *time.Time) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	query := database.DB.Model(&models.Message{}).Where("tenant_id = ?", tenantID)

	// 按时间范围过滤
	if startTime != nil {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime != nil {
		query = query.Where("created_at >= ?", endTime)
	}

	// 总消息数
	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("failed to count total messages: %w", err)
	}
	stats["total_count"] = totalCount

	// 按消息类型统计
	var typeStats []struct {
		MsgType string `json:"msg_type"`
		Count   int64  `json:"count"`
	}
	if err := query.Select("msg_type, count(*) as count").Group("msg_type").Find(&typeStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get message type stats: %w", err)
	}
	stats["type_stats"] = typeStats

	// 按发送者类型统计
	var senderStats []struct {
		SenderType string `json:"sender_type"`
		Count      int64  `json:"count"`
	}
	if err := query.Select("sender_type, count(*) as count").Group("sender_type").Find(&senderStats).Error; err != nil {
		return nil, fmt.Errorf("failed to get sender type stats: %w", err)
	}
	stats["sender_stats"] = senderStats

	return stats, nil
}
