package main

import (
	"log"

	"ovpn-admin/internal/auth"
	"ovpn-admin/internal/config"
	"ovpn-admin/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	var db *gorm.DB
	var err error
	if cfg.Database.Type == "postgres" {
		db, err = gorm.Open(postgres.Open(cfg.Database.DSN), &gorm.Config{})
	} else {
		db, err = gorm.Open(sqlite.Open(cfg.Database.DSN), &gorm.Config{})
	}
	if err != nil {
		log.Fatal("数据库连接失败:", err)
	}

	db.AutoMigrate(&model.User{})

	// 检查是否已存在 admin 用户
	var count int64
	db.Model(&model.User{}).Where("username = ?", "admin").Count(&count)
	if count > 0 {
		log.Println("⚠️  admin 用户已存在,跳过创建")
		return
	}

	// 创建默认管理员
	hashedPassword, err := auth.HashPassword("admin123")
	if err != nil {
		log.Fatal("密码加密失败:", err)
	}

	user := &model.User{
		Username:   "admin",
		Password:   hashedPassword,
		Email:      "admin@example.com",
		Role:       "admin",
		MFAEnabled: false,
	}

	if err := db.Create(user).Error; err != nil {
		log.Fatal("创建用户失败:", err)
	}

	log.Println("✅ 默认管理员账号创建成功!")
	log.Println("   用户名: admin")
	log.Println("   密码: admin123")
	log.Println("   ⚠️  请登录后立即修改密码!")
}
