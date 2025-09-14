package database

import (
	"fmt"
	"log"
	"time"

	"go-webhook/config"
	"go-webhook/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Init 初始化数据库连接
func Init() error {
	var err error

	dsn := config.GetDSN()

	// 配置GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	// 连接数据库
	DB, err = gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// 获取底层sql.DB对象
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(config.GlobalConfig.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.GlobalConfig.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

// AutoMigrate 自动迁移数据库表结构
func AutoMigrate() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	// 自动迁移所有模型
	err := DB.AutoMigrate(
		&models.Tenant{},
		&models.User{},
		&models.Group{},
		&models.GroupMember{},
		&models.Bot{},
		&models.Message{},
		&models.WebhookReceipt{},
		&models.Delivery{},
	)

	if err != nil {
		return fmt.Errorf("failed to auto migrate: %w", err)
	}

	log.Println("Database tables migrated successfully")
	return nil
}

// CreateIndexes 创建必要的索引
func CreateIndexes() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	// 创建复合索引
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_groups_tenant ON groups(tenant_id)",
		"CREATE INDEX IF NOT EXISTS idx_bots_group ON bots(group_id)",
		"CREATE INDEX IF NOT EXISTS idx_messages_group_time ON messages(group_id, created_at DESC)",
		"CREATE UNIQUE INDEX IF NOT EXISTS uid_msg_dedupe ON messages(tenant_id, dedupe_key) WHERE dedupe_key IS NOT NULL",
		"CREATE INDEX IF NOT EXISTS idx_webhook_receipts_bot ON webhook_receipts(bot_id)",
		"CREATE INDEX IF NOT EXISTS idx_webhook_receipts_status ON webhook_receipts(status)",
		"CREATE INDEX IF NOT EXISTS idx_deliveries_status ON deliveries(dead_letter, next_try_at)",
	}

	for _, index := range indexes {
		if err := DB.Exec(index).Error; err != nil {
			return fmt.Errorf("failed to create index %s: %w", index, err)
		}
	}

	log.Println("Database indexes created successfully")
	return nil
}

// Close 关闭数据库连接
func Close() error {
	if DB == nil {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}

	return sqlDB.Close()
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}
