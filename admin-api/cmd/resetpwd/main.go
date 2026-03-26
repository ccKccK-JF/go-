package main

import (
	"admin-api/common/util"
	"admin-api/pkg/db"
	"admin-api/api/entity"
	"fmt"
)

func main() {
	_ = db.SetupDBLink()
	username := "admin"
	password := "admin123456"
	hashed := util.EncryptionMd5(password)
	
	var admin entity.SysAdmin
	result := db.Db.Where("username = ?", username).First(&admin)
	if result.Error != nil {
		fmt.Printf("未找到用户 %s，错误: %v\n", username, result.Error)
		return
	}
	
	fmt.Printf("用户: %s\n", username)
	fmt.Printf("数据库中的 MD5: %s\n", admin.Password)
	fmt.Printf("预期 MD5 (admin123456): %s\n", hashed)
	
	if admin.Password != hashed {
		fmt.Println("密码不一致，正在重置...")
		admin.Password = hashed
		db.Db.Save(&admin)
		fmt.Println("密码已重置为 admin123456")
	} else {
		fmt.Println("密码已是 admin123456，无需重置")
	}
}
