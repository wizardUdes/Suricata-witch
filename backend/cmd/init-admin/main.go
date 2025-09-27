package main

import (
	"fmt"
	"log"

	"netwatch/internal/config"
	"netwatch/internal/models"
	"netwatch/pkg/database"
	"netwatch/pkg/logger"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func main() {
	fmt.Println("开始初始化admin用户...")

	// 使用默认数据库配置
	cfg := &config.DatabaseConfig{
		Driver:          "mysql",
		Host:            "localhost",
		Port:            3306,
		Database:        "netwatch",
		Username:        "root",
		Password:        "",
		MaxOpenConns:    100,
		MaxIdleConns:    10,
		ConnMaxLifetime: 3600,
	}

	fmt.Printf("连接数据库: %s@%s:%d/%s\n", cfg.Username, cfg.Host, cfg.Port, cfg.Database)

	// 初始化一个简单的logger
	logger.Init("info", "text")

	// 连接数据库
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 自动迁移表结构
	if err := migrateDatabase(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 创建admin用户
	if err := createAdminUser(db); err != nil {
		log.Fatalf("创建admin用户失败: %v", err)
	}

	fmt.Println("Admin用户初始化完成！")
	fmt.Println("用户名: admin")
	fmt.Println("密码: admin123")
	fmt.Println("邮箱: admin@netwatch.com")
	fmt.Println("角色: 管理员")
}

// migrateDatabase 迁移数据库表结构
func migrateDatabase(db *gorm.DB) error {
	fmt.Println("正在迁移数据库表结构...")
	return db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.OperationLog{},
		&models.SystemConfig{},
		&models.Alert{},
		&models.Node{},
		&models.Rule{},
		&models.Whitelist{},
	)
}

// createAdminUser 创建admin用户
func createAdminUser(db *gorm.DB) error {
	// 检查admin用户是否已存在
	var existingUser models.User
	err := db.Where("username = ?", "admin").First(&existingUser).Error
	if err == nil {
		fmt.Println("Admin用户已存在，跳过创建")
		return nil
	}

	// 创建admin角色（如果不存在）
	var adminRole models.Role
	err = db.Where("name = ?", "admin").First(&adminRole).Error
	if err == gorm.ErrRecordNotFound {
		adminRole = models.Role{
			Name:        "admin",
			DisplayName: "Administrator",
			Description: "System administrator with all permissions",
			Status:      models.RoleStatusActive,
		}
		if err := db.Create(&adminRole).Error; err != nil {
			return fmt.Errorf("创建admin角色失败: %w", err)
		}
		fmt.Println("Admin角色创建成功")
	}

	// 加密密码
	password := "admin123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}

	// 创建admin用户
	adminUser := models.User{
		Username: "admin",
		Email:    "admin@netwatch.com",
		Password: string(hashedPassword),
		RealName: "System Administrator",
		Status:   models.UserStatusActive,
	}

	if err := db.Create(&adminUser).Error; err != nil {
		return fmt.Errorf("创建admin用户失败: %w", err)
	}

	// 分配admin角色给用户
	if err := db.Model(&adminUser).Association("Roles").Append(&adminRole); err != nil {
		return fmt.Errorf("分配admin角色失败: %w", err)
	}

	fmt.Println("Admin用户创建成功")
	return nil
}