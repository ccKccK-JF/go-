package main

import (
	"admin-api/pkg/db"
	"fmt"
)

func main() {
	_ = db.SetupDBLink()
	
	var count int64
	db.Db.Table("sys_role_menu").Where("role_id = 1").Count(&count)
	fmt.Printf("RoleID=1 的菜单权限数: %d\n", count)
	
	if count == 0 {
		fmt.Println("RoleID=1 没有菜单权限，正在分配所有菜单...")
		db.Db.Exec("INSERT INTO sys_role_menu (role_id, menu_id) SELECT 1, id FROM sys_menu")
		fmt.Println("分配完成")
	}
}
