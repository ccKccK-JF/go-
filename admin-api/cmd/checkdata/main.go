package main

import (
	"admin-api/pkg/db"
	"fmt"
	"admin-api/api/entity"
)

func main() {
	_ = db.SetupDBLink()
	
	var menus []entity.SysMenu
	db.Db.Limit(5).Find(&menus)
	
	fmt.Println("菜单数据示例:")
	for _, m := range menus {
		fmt.Printf("ID: %d, Name: %s, Type: %d, Status: %d, ParentID: %d\n", m.ID, m.MenuName, m.MenuType, m.MenuStatus, m.ParentId)
	}

	var roles []entity.SysRole
	db.Db.Find(&roles)
	fmt.Println("\n角色数据示例:")
	for _, r := range roles {
		fmt.Printf("ID: %d, Name: %s, Status: %d\n", r.ID, r.RoleName, r.Status)
	}

	var adminRoles []entity.SysAdminRole
	db.Db.Where("admin_id = 89").Find(&adminRoles)
	fmt.Println("\nAdmin(89) 角色绑定:")
	for _, ar := range adminRoles {
		fmt.Printf("AdminID: %d, RoleID: %d\n", ar.AdminId, ar.RoleId)
	}
}
