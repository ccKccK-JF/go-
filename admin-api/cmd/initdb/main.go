package main

import (
	"admin-api/api/entity"
	"admin-api/common/util"
	"admin-api/pkg/db"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	_ = db.SetupDBLink()

	ensureTables()

	var count int64
	if err := db.Db.Model(&entity.SysAdmin{}).Count(&count).Error; err != nil {
		panic(err)
	}

	if count > 0 {
		var admins []entity.SysAdmin
		_ = db.Db.Select("id", "username", "status", "create_time").Order("id asc").Limit(50).Find(&admins).Error
		fmt.Printf("sys_admin 已存在记录：%d 条\n", count)
		for _, a := range admins {
			fmt.Printf("- id=%d username=%s status=%d\n", a.ID, a.Username, a.Status)
		}
		return
	}

	username := strings.TrimSpace(os.Getenv("INIT_ADMIN_USERNAME"))
	if username == "" {
		username = "admin"
	}
	plainPwd := os.Getenv("INIT_ADMIN_PASSWORD")
	if plainPwd == "" {
		plainPwd = "admin123456"
	}

	admin := entity.SysAdmin{
		Username:   username,
		Password:   util.EncryptionMd5(plainPwd),
		Nickname:   "管理员",
		Status:     1,
		CreateTime: util.HTime{Time: time.Now()},
	}
	if err := db.Db.Create(&admin).Error; err != nil {
		panic(err)
	}

	fmt.Println("已创建默认管理员账号：")
	fmt.Printf("- username=%s\n", username)
	fmt.Println("请尽快登录后修改密码")
}

func ensureTables() {
	if !db.Db.Migrator().HasTable("sys_admin") {
		if err := db.Db.Exec(`
CREATE TABLE IF NOT EXISTS sys_admin (
  id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
  post_id BIGINT DEFAULT NULL COMMENT '岗位id',
  dept_id BIGINT DEFAULT NULL COMMENT '部门id',
  username VARCHAR(64) NOT NULL COMMENT '用户账号',
  password VARCHAR(64) NOT NULL COMMENT '密码',
  nickname VARCHAR(64) DEFAULT NULL COMMENT '昵称',
  status INT NOT NULL DEFAULT 1 COMMENT '帐号启用状态：1->启用,2->禁用',
  icon VARCHAR(500) DEFAULT NULL COMMENT '头像',
  email VARCHAR(64) DEFAULT NULL COMMENT '邮箱',
  phone VARCHAR(64) DEFAULT NULL COMMENT '电话',
  note VARCHAR(500) DEFAULT NULL COMMENT '备注',
  create_time DATETIME NOT NULL COMMENT '创建时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_sys_admin_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`).Error; err != nil {
			panic(err)
		}
	}

	if !db.Db.Migrator().HasTable("sys_admin_role") {
		if err := db.Db.Exec(`
CREATE TABLE IF NOT EXISTS sys_admin_role (
  role_id BIGINT UNSIGNED NOT NULL COMMENT '角色id',
  admin_id BIGINT UNSIGNED NOT NULL COMMENT '用户id',
  KEY idx_sys_admin_role_admin_id (admin_id),
  KEY idx_sys_admin_role_role_id (role_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`).Error; err != nil {
			panic(err)
		}
	}
}
