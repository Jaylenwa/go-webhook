package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

// GenerateUUID 生成UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// GenerateToken 生成机器人Token
func GenerateToken() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const length = 32

	rand.Seed(time.Now().UnixNano())

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}

	return string(b)
}

// GenerateSecret 生成机器人Secret
func GenerateSecret() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	const length = 64

	rand.Seed(time.Now().UnixNano())

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}

	return string(b)
}

// GenerateDedupeKey 生成消息去重键
func GenerateDedupeKey(tenantID uint, source string, content string) string {
	return fmt.Sprintf("%d_%s_%s", tenantID, source, content)
}

// VerifySignature 验证Webhook签名
func VerifySignature(secret string, timestamp int64, body []byte, signature string) bool {
	// 构建签名字符串
	message := fmt.Sprintf("%d.%s", timestamp, string(body))

	// 计算HMAC
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// IsTimestampValid 检查时间戳是否有效（5分钟内）
func IsTimestampValid(timestamp int64) bool {
	now := time.Now().UnixMilli()
	diff := now - timestamp

	// 允许5分钟的时间差
	return diff >= 0 && diff <= 5*60*1000
}

// FormatTimestamp 格式化时间戳
func FormatTimestamp(timestamp int64) string {
	t := time.UnixMilli(timestamp)
	return t.Format("2006-01-02 15:04:05")
}

// ParseTimestamp 解析时间戳字符串
func ParseTimestamp(timestampStr string) (int64, error) {
	t, err := time.Parse("2006-01-02 15:04:05", timestampStr)
	if err != nil {
		return 0, err
	}
	return t.UnixMilli(), nil
}

// RetryDelay 计算重试延迟时间
func RetryDelay(attempt int, baseDelay time.Duration) time.Duration {
	// 指数退避策略
	delay := baseDelay * time.Duration(1<<attempt)

	// 最大延迟限制为1小时
	maxDelay := time.Hour
	if delay > maxDelay {
		delay = maxDelay
	}

	return delay
}

// IsRetryableError 判断错误是否可重试
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// 这里可以根据具体错误类型判断是否可重试
	// 例如网络错误、超时等
	errStr := err.Error()

	retryableErrors := []string{
		"timeout",
		"connection refused",
		"network unreachable",
		"temporary failure",
		"service unavailable",
	}

	for _, retryableErr := range retryableErrors {
		if contains(errStr, retryableErr) {
			return true
		}
	}

	return false
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsSubstring(s, substr))))
}

// containsSubstring 检查字符串中间是否包含子字符串
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
