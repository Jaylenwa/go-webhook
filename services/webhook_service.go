package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go-webhook/database"
	"go-webhook/models"
	"go-webhook/utils"
)

// WebhookService Webhook服务
type WebhookService struct{}

// NewWebhookService 创建Webhook服务实例
func NewWebhookService() *WebhookService {
	return &WebhookService{}
}

// ProcessWebhook 处理Webhook请求
func (s *WebhookService) ProcessWebhook(token string, headers map[string]string, body []byte) (*models.WebhookReceipt, error) {
	// 根据Token查找机器人
	botService := NewBotService()
	bot, err := botService.GetBotByToken(token)
	if err != nil {
		return nil, fmt.Errorf("bot not found: %w", err)
	}

	// 检查机器人状态
	if bot.Status == 0 {
		return nil, errors.New("bot is disabled")
	}

	// 生成请求ID
	requestID := utils.GenerateUUID()

	// 创建Webhook记录
	// 转换headers为map[string]interface{}
	headersInterface := make(map[string]interface{})
	for k, v := range headers {
		headersInterface[k] = v
	}

	receipt := &models.WebhookReceipt{
		TenantID:       bot.TenantID,
		BotID:          bot.ID,
		RequestID:      requestID,
		RequestHeaders: models.JSON(headersInterface),
		RequestBody:    models.JSON{"raw": string(body)},
		Status:         "accepted",
		CreatedAt:      time.Now(),
	}

	// 验证签名
	// if err := s.verifySignature(bot.Secret, headers, body); err != nil {
	// 	receipt.Status = "failed"
	// 	receipt.Error = err.Error()
	// 	if err := database.DB.Create(receipt).Error; err != nil {
	// 		return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
	// 	}
	// 	return receipt, fmt.Errorf("signature verification failed: %w", err)
	// }

	// 验证时间戳
	timestamp, err := s.extractTimestamp(headers)
	if err != nil {
		receipt.Status = "failed"
		receipt.Error = err.Error()
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, fmt.Errorf("timestamp validation failed: %w", err)
	}

	receipt.Timestamp = timestamp

	// 检查时间戳有效性
	// if !utils.IsTimestampValid(timestamp) {
	// 	receipt.Status = "failed"
	// 	receipt.Error = "timestamp is too old or invalid"
	// 	if err := database.DB.Create(receipt).Error; err != nil {
	// 		return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
	// 	}
	// 	return receipt, errors.New("timestamp is too old or invalid")
	// }

	// 解析消息内容
	var webhookData map[string]interface{}
	if err := json.Unmarshal(body, &webhookData); err != nil {
		receipt.Status = "failed"
		receipt.Error = fmt.Sprintf("failed to parse webhook data: %v", err)
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, fmt.Errorf("failed to parse webhook data: %w", err)
	}

	// 检查消息类型
	msgType, ok := webhookData["msg_type"].(string)
	if !ok {
		receipt.Status = "failed"
		receipt.Error = "message type is required"
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, errors.New("message type is required")
	}

	// 检查消息内容
	content, ok := webhookData["content"].(map[string]interface{})
	if !ok {
		receipt.Status = "failed"
		receipt.Error = "message content is required"
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, errors.New("message content is required")
	}

	// 检查机器人权限
	hasPermission, err := botService.CheckPermission(bot.ID, "send_message")
	if err != nil {
		receipt.Status = "failed"
		receipt.Error = fmt.Sprintf("permission check failed: %v", err)
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, fmt.Errorf("permission check failed: %w", err)
	}

	if !hasPermission {
		receipt.Status = "failed"
		receipt.Error = "bot does not have permission to send messages"
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, errors.New("bot does not have permission to send messages")
	}

	// 创建消息
	messageService := NewMessageService()
	metadata := make(map[string]interface{})
	if meta, exists := webhookData["metadata"]; exists {
		if metaMap, ok := meta.(map[string]interface{}); ok {
			metadata = metaMap
		}
	}

	// 添加Webhook相关信息到元数据
	metadata["webhook_request_id"] = requestID
	metadata["webhook_source"] = "external"

	// 生成去重键
	dedupeKey := ""
	if dedupeKeyStr, exists := webhookData["dedupe_key"].(string); exists {
		dedupeKey = dedupeKeyStr
	}

	message, err := messageService.CreateMessage(
		bot.TenantID,
		bot.GroupID,
		bot.ID,
		"bot",
		msgType,
		content,
		metadata,
		dedupeKey,
	)

	if err != nil {
		receipt.Status = "failed"
		receipt.Error = err.Error()
		if err := database.DB.Create(receipt).Error; err != nil {
			return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
		}
		return receipt, fmt.Errorf("failed to create message: %w", err)
	}

	// 保存Webhook记录
	if err := database.DB.Create(receipt).Error; err != nil {
		return nil, fmt.Errorf("failed to create webhook receipt: %w", err)
	}

	// 异步处理消息分发
	go s.distributeMessage(message)

	return receipt, nil
}

// verifySignature 验证Webhook签名
func (s *WebhookService) verifySignature(secret string, headers map[string]string, body []byte) error {
	signature := headers["X-Signature"]
	if signature == "" {
		return errors.New("signature header is missing")
	}

	timestamp := headers["X-Timestamp"]
	if timestamp == "" {
		return errors.New("timestamp header is missing")
	}

	// 构建签名字符串
	message := timestamp + "." + string(body)

	// 计算HMAC
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	// 比较签名
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return errors.New("invalid signature")
	}

	return nil
}

// extractTimestamp 提取时间戳
func (s *WebhookService) extractTimestamp(headers map[string]string) (int64, error) {
	timestampStr := headers["X-Timestamp"]
	if timestampStr == "" {
		return 0, errors.New("timestamp header is missing")
	}

	timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid timestamp format: %w", err)
	}

	return timestamp, nil
}

// distributeMessage 分发消息给群组成员
func (s *WebhookService) distributeMessage(message *models.Message) {
	// 这里可以实现消息分发的逻辑
	// 例如：推送给在线用户、发送通知等
	// 暂时跳过实现
}

// GetWebhookReceipts 获取Webhook接收记录
func (s *WebhookService) GetWebhookReceipts(botID uint, page, pageSize int, status string) ([]models.WebhookReceipt, int64, error) {
	var receipts []models.WebhookReceipt
	var total int64

	query := database.DB.Model(&models.WebhookReceipt{}).Where("bot_id = ?", botID)

	// 按状态过滤
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count webhook receipts: %w", err)
	}

	// 分页查询，按时间倒序
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).
		Preload("Tenant").Preload("Bot").
		Find(&receipts).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list webhook receipts: %w", err)
	}

	return receipts, total, nil
}

// RetryFailedWebhook 重试失败的Webhook
func (s *WebhookService) RetryFailedWebhook(receiptID uint) error {
	var receipt models.WebhookReceipt
	if err := database.DB.First(&receipt, receiptID).Error; err != nil {
		return fmt.Errorf("webhook receipt not found: %w", err)
	}

	if receipt.Status != "failed" {
		return errors.New("webhook receipt is not failed")
	}

	// 增加重试次数
	receipt.RetryCount++

	// 计算下次重试时间
	nextRetry := time.Now().Add(utils.RetryDelay(receipt.RetryCount, time.Minute))
	receipt.NextRetryAt = &nextRetry

	// 更新记录
	if err := database.DB.Save(&receipt).Error; err != nil {
		return fmt.Errorf("failed to update webhook receipt: %w", err)
	}

	// 异步重试
	go s.retryWebhook(&receipt)

	return nil
}

// retryWebhook 重试Webhook
func (s *WebhookService) retryWebhook(receipt *models.WebhookReceipt) {
	// 这里可以实现重试逻辑
	// 例如：重新发送HTTP请求、重新处理消息等
	// 暂时跳过实现
}

// SendWebhook 发送Webhook到外部系统
func (s *WebhookService) SendWebhook(ctx context.Context, targetURL string, payload interface{}, headers map[string]string) (*http.Response, error) {
	// 序列化payload
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置默认headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Go-Webhook/1.0")

	// 设置自定义headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send webhook: %w", err)
	}

	return resp, nil
}
