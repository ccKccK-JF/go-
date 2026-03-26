package main

import (
	"admin-api/pkg/db"
	"fmt"
)

func main() {
	_ = db.SetupDBLink()
	
	var menuCount int64
	db.Db.Table("sys_menu").Count(&menuCount)
	fmt.Printf("sys_menu 记录数: %d\n", menuCount)
	
	var roleCount int64
	db.Db.Table("sys_role").Count(&roleCount)
	fmt.Printf("sys_role 记录数: %d\n", roleCount)
	
	var roleMenuCount int64
	db.Db.Table("sys_role_menu").Count(&roleMenuCount)
	fmt.Printf("sys_role_menu 记录数: %d\n", roleMenuCount)
	
	var adminRoleCount int64
	db.Db.Table("sys_admin_role").Count(&adminRoleCount)
	fmt.Printf("sys_admin_role 记录数: %d\n", adminRoleCount)

	if menuCount == 0 {
		fmt.Println("菜单表为空，正在插入初始化数据...")
		// 插入一级菜单
		db.Db.Exec("INSERT INTO sys_menu (id, menu_name, menu_type, url, icon, parent_id, order_num, menu_status) VALUES (1, '系统管理', 'M', '', 'setting', 0, 1, 1)")
		// 插入二级菜单
		db.Db.Exec("INSERT INTO sys_menu (id, menu_name, menu_type, url, icon, parent_id, order_num, menu_status) VALUES (2, '用户管理', 'C', '/admin', 'user', 1, 1, 1)")
		db.Db.Exec("INSERT INTO sys_menu (id, menu_name, menu_type, url, icon, parent_id, order_num, menu_status) VALUES (3, '角色管理', 'C', '/role', 'peoples', 1, 2, 1)")
		db.Db.Exec("INSERT INTO sys_menu (id, menu_name, menu_type, url, icon, parent_id, order_num, menu_status) VALUES (4, '菜单管理', 'C', '/menu', 'tree-table', 1, 3, 1)")
	}

	if roleCount == 0 {
		fmt.Println("角色表为空，正在插入初始化数据...")
		db.Db.Exec("INSERT INTO sys_role (id, role_name, role_key, role_status, create_time) VALUES (1, '超级管理员', 'admin', 1, NOW())")
	}

	// 确保 admin 用户 (ID=89) 拥有该角色
	var count int64
	db.Db.Table("sys_admin_role").Where("admin_id = 89").Count(&count)
	if count == 0 {
		fmt.Println("正在为 admin (ID=89) 分配超级管理员角色...")
		db.Db.Exec("INSERT INTO sys_admin_role (admin_id, role_id) VALUES (89, 1)")
	}

	// 确保角色拥有菜单权限
	db.Db.Table("sys_role_menu").Count(&roleMenuCount)
	if roleMenuCount == 0 {
		fmt.Println("正在为超级管理员分配菜单权限...")
		db.Db.Exec("INSERT INTO sys_role_menu (role_id, menu_id) VALUES (1, 1), (1, 2), (1, 3), (1, 4)")
	}
	
	fmt.Println("数据初始化完成！")
}
