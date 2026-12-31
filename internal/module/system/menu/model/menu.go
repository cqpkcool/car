package model

import (
	"time"
)

// Menu 菜单模型
type Menu struct {
	ID         int64     `json:"id" gorm:"primarykey;type:bigint(20);comment:菜单ID"`
	RootId     int64     `json:"rootId" gorm:"column:root_id;comment:根id;"`
	ParentID   int64     `json:"parent_id" gorm:"type:bigint(20);default:0;comment:父菜单ID"`
	Name       string    `json:"name" gorm:"type:varchar(50);not null;comment:菜单名称"`
	Path       string    `json:"path" gorm:"type:varchar(200);comment:路由路径"`
	Component  string    `json:"component" gorm:"type:varchar(255);comment:组件路径"`
	Icon       string    `json:"icon" gorm:"type:varchar(50);comment:菜单图标"`
	Sort       int       `json:"sort" gorm:"type:int(11);default:0;comment:排序"`
	Type       int8      `json:"type" gorm:"type:tinyint(4);not null;comment:菜单类型(1:目录,2:菜单,3:按钮)"`
	Permission string    `json:"permission" gorm:"type:varchar(100);comment:权限标识"`
	Status     int8      `json:"status" gorm:"type:tinyint(4);not null;default:1;comment:状态(0:禁用,1:启用)"`
	CreateTime time.Time `json:"create_time" gorm:"column:create_time;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdateTime time.Time `json:"update_time" gorm:"column:update_time;type:datetime;comment:更新时间"`
	Children   []*Menu   `json:"children" gorm:"-"`
	Checked    bool      `json:"checked" gorm:"-"`
}

// TableName 指定表名
func (Menu) TableName() string {
	return "sys_menu"
}
