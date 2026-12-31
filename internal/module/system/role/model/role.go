package model

import (
	"time"
)

// Role 角色模型
type Role struct {
	ID         int64     `json:"id" gorm:"primaryKey;autoIncrement;comment:角色ID"`        // 角色ID
	RoleName   string    `json:"role_name" gorm:"size:50;not null;comment:角色名称"`         // 角色名称
	RoleCode   string    `json:"role_code" gorm:"size:50;not null;comment:角色编码"`         // 角色编码
	Status     int8      `json:"status" gorm:"not null;default:1;comment:状态(0:禁用,1:启用)"` // 状态
	CreateTime time.Time `json:"create_time" gorm:"autoCreateTime;comment:创建时间"`         // 创建时间
	UpdateTime time.Time `json:"update_time" gorm:"autoUpdateTime;comment:更新时间"`         // 更新时间
}

// TableName 指定表名
func (Role) TableName() string {
	return "sys_roles"
}
