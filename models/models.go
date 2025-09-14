package models

import (
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Tenant 租户
type Tenant struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:128;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// User 用户
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	TenantID  uint           `json:"tenant_id" gorm:"not null;index"`
	Name      string         `json:"name" gorm:"size:128;not null"`
	Email     string         `json:"email" gorm:"size:256;uniqueIndex"`
	Status    int            `json:"status" gorm:"default:1"` // 1: 启用, 0: 禁用
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// 关联
	Tenant Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
}

// Group 群组
type Group struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	TenantID    uint           `json:"tenant_id" gorm:"not null;index"`
	Name        string         `json:"name" gorm:"size:128;not null"`
	Description string         `json:"description" gorm:"size:500"`
	IsPrivate   bool           `json:"is_private" gorm:"default:false"`
	CreatedBy   uint           `json:"created_by" gorm:"index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// 关联
	Tenant  Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
	Creator User   `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}

// GroupMember 群组成员
type GroupMember struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	GroupID    uint      `json:"group_id" gorm:"not null;index"`
	MemberID   uint      `json:"member_id" gorm:"not null"`
	MemberType string    `json:"member_type" gorm:"size:10;not null"`  // user, bot
	Role       string    `json:"role" gorm:"size:32;default:'member'"` // owner, admin, member
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// 关联
	Group Group `json:"group,omitempty" gorm:"foreignKey:GroupID"`
}

// Bot 机器人
type Bot struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	TenantID    uint           `json:"tenant_id" gorm:"not null;index"`
	GroupID     uint           `json:"group_id" gorm:"not null;index"`
	Name        string         `json:"name" gorm:"size:128;not null"`
	Description string         `json:"description" gorm:"size:500"`
	Token       string         `json:"token" gorm:"size:64;uniqueIndex;not null"`
	Secret      string         `json:"secret" gorm:"size:128;not null"`
	Status      int            `json:"status" gorm:"default:1"` // 1: 启用, 0: 禁用
	Permissions JSON           `json:"permissions" gorm:"type:jsonb;default:'{}'"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// 关联
	Tenant Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
	Group  Group  `json:"group,omitempty" gorm:"foreignKey:GroupID"`
}

// Message 消息
type Message struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	TenantID   uint           `json:"tenant_id" gorm:"not null;index"`
	GroupID    uint           `json:"group_id" gorm:"not null;index"`
	SenderID   uint           `json:"sender_id" gorm:"not null"`
	SenderType string         `json:"sender_type" gorm:"size:10;not null"` // user, bot
	MsgType    string         `json:"msg_type" gorm:"size:32;not null"`    // text, card, markdown, file
	Content    JSON           `json:"content" gorm:"type:jsonb;not null"`
	Metadata   JSON           `json:"metadata" gorm:"type:jsonb;default:'{}'"`
	DedupeKey  string         `json:"dedupe_key" gorm:"size:64;index"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// 关联
	Tenant Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
	Group  Group  `json:"group,omitempty" gorm:"foreignKey:GroupID"`
}

// WebhookReceipt Webhook接收记录
type WebhookReceipt struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	TenantID       uint           `json:"tenant_id" gorm:"not null;index"`
	BotID          uint           `json:"bot_id" gorm:"not null;index"`
	RequestID      string         `json:"request_id" gorm:"size:64;uniqueIndex"`
	RequestHeaders JSON           `json:"request_headers" gorm:"type:jsonb;not null"`
	RequestBody    JSON           `json:"request_body" gorm:"type:jsonb;not null"`
	Signature      string         `json:"signature" gorm:"size:256"`
	Timestamp      int64          `json:"timestamp"`                      // Unix timestamp in milliseconds
	Status         string         `json:"status" gorm:"size:32;not null"` // accepted, failed, duplicated
	Error          string         `json:"error" gorm:"type:text"`
	RetryCount     int            `json:"retry_count" gorm:"default:0"`
	NextRetryAt    *time.Time     `json:"next_retry_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// 关联
	Tenant Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
	Bot    Bot    `json:"bot,omitempty" gorm:"foreignKey:BotID"`
}

// Delivery 出站投递结果
type Delivery struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	TenantID    uint           `json:"tenant_id" gorm:"not null;index"`
	TargetURL   string         `json:"target_url" gorm:"type:text;not null"`
	Payload     JSON           `json:"payload" gorm:"type:jsonb;not null"`
	Attempt     int            `json:"attempt" gorm:"default:0"`
	MaxAttempts int            `json:"max_attempts" gorm:"default:6"`
	LastStatus  int            `json:"last_status"`
	LastError   string         `json:"last_error" gorm:"type:text"`
	NextTryAt   *time.Time     `json:"next_try_at"`
	DeadLetter  bool           `json:"dead_letter" gorm:"default:false"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// 关联
	Tenant Tenant `json:"tenant,omitempty" gorm:"foreignKey:TenantID"`
}

// JSON 自定义JSON类型
type JSON map[string]interface{}

// Value 实现 driver.Valuer 接口
func (j JSON) Value() (interface{}, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现 sql.Scanner 接口
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return fmt.Errorf("cannot scan %T into JSON", value)
	}
}

// MarshalJSON 实现 json.Marshaler 接口
func (j JSON) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return json.Marshal(map[string]interface{}(j))
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (j *JSON) UnmarshalJSON(data []byte) error {
	if j == nil {
		*j = make(JSON)
	}
	return json.Unmarshal(data, (*map[string]interface{})(j))
}

// TableName 指定表名
func (Tenant) TableName() string {
	return "tenants"
}

func (User) TableName() string {
	return "users"
}

func (Group) TableName() string {
	return "groups"
}

func (GroupMember) TableName() string {
	return "group_members"
}

func (Bot) TableName() string {
	return "bots"
}

func (Message) TableName() string {
	return "messages"
}

func (WebhookReceipt) TableName() string {
	return "webhook_receipts"
}

func (Delivery) TableName() string {
	return "deliveries"
}
