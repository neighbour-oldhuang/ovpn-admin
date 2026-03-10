package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"

	"ovpn-admin/internal/auth"
	"ovpn-admin/internal/config"
	"ovpn-admin/internal/model"

	"golang.org/x/term"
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

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("输入管理员用户名: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("输入管理员邮箱: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	fmt.Print("输入密码: ")
	passwordBytes, _ := term.ReadPassword(int(syscall.Stdin))
	password := string(passwordBytes)
	fmt.Println()

	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		log.Fatal("密码加密失败:", err)
	}

	user := &model.User{
		Username:   username,
		Password:   hashedPassword,
		Email:      email,
		Role:       "admin",
		MFAEnabled: false,
	}

	if err := db.Create(user).Error; err != nil {
		log.Fatal("创建用户失败:", err)
	}

	fmt.Printf("\n✅ 管理员账号创建成功!\n")
	fmt.Printf("用户名: %s\n", username)
	fmt.Printf("邮箱: %s\n", email)
	fmt.Printf("角色: admin\n")
}
