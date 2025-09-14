package controllers

import (
	"io"
	"net/http"
	"strconv"

	"go-webhook/services"

	"github.com/gin-gonic/gin"
)

// WebhookController Webhook控制器
type WebhookController struct {
	webhookService *services.WebhookService
}

// NewWebhookController 创建Webhook控制器实例
func NewWebhookController() *WebhookController {
	return &WebhookController{
		webhookService: services.NewWebhookService(),
	}
}

// HandleWebhook 处理Webhook请求
func (c *WebhookController) HandleWebhook(ctx *gin.Context) {
	token := ctx.Param("token")
	if token == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid webhook URL",
			"message": "Token is required",
		})
		return
	}

	// 读取请求体
	body, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to read request body",
			"message": err.Error(),
		})
		return
	}

	// 提取请求头
	headers := make(map[string]string)
	for key, values := range ctx.Request.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	// 处理Webhook
	receipt, err := c.webhookService.ProcessWebhook(token, headers, body)
	if err != nil {
		// 如果Webhook处理失败，返回错误响应
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":      "Webhook processing failed",
			"message":    err.Error(),
			"request_id": receipt.RequestID,
		})
		return
	}

	// 返回成功响应
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Webhook processed successfully",
		"data": gin.H{
			"request_id": receipt.RequestID,
			"status":     receipt.Status,
		},
	})
}

// GetWebhookReceipts 获取Webhook接收记录
func (c *WebhookController) GetWebhookReceipts(ctx *gin.Context) {
	botIDStr := ctx.Param("bot_id")
	if botIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Bot ID is required",
			"message": "Bot ID must be provided",
		})
		return
	}

	// 解析分页参数
	pageStr := ctx.DefaultQuery("page", "1")
	pageSizeStr := ctx.DefaultQuery("page_size", "10")
	status := ctx.Query("status")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 解析Bot ID
	botID, err := strconv.ParseUint(botIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid bot ID",
			"message": "Bot ID must be a valid number",
		})
		return
	}

	receipts, total, err := c.webhookService.GetWebhookReceipts(uint(botID), page, pageSize, status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get webhook receipts",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"receipts": receipts,
			"pagination": gin.H{
				"page":        page,
				"page_size":   pageSize,
				"total":       total,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		},
	})
}

// RetryWebhook 重试失败的Webhook
func (c *WebhookController) RetryWebhook(ctx *gin.Context) {
	receiptIDStr := ctx.Param("receipt_id")
	if receiptIDStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Receipt ID is required",
			"message": "Receipt ID must be provided",
		})
		return
	}

	// 解析Receipt ID
	receiptID, err := strconv.ParseUint(receiptIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid receipt ID",
			"message": "Receipt ID must be a valid number",
		})
		return
	}

	if err := c.webhookService.RetryFailedWebhook(uint(receiptID)); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to retry webhook",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Webhook retry initiated successfully",
	})
}

// SendWebhook 发送Webhook到外部系统
func (c *WebhookController) SendWebhook(ctx *gin.Context) {
	var request struct {
		TargetURL string            `json:"target_url" binding:"required"`
		Payload   interface{}       `json:"payload" binding:"required"`
		Headers   map[string]string `json:"headers"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// 发送Webhook
	resp, err := c.webhookService.SendWebhook(ctx, request.TargetURL, request.Payload, request.Headers)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to send webhook",
			"message": err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to read response",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"status_code": resp.StatusCode,
			"response":    string(respBody),
		},
	})
}
