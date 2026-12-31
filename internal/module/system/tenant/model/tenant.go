package model

import (
	"time"

	"gorm.io/gorm"
)

// Tenant 租户模型
type Tenant struct {
	ID         int64     `json:"id" gorm:"primary_key"`
	TenantName string    `json:"tenant_name" gorm:"column:tenant_name;not null;comment:租户名称"`
	Status     int       `json:"status" gorm:"column:status;not null;comment:状态(0:禁用,1:启用)"`
	CreateTime time.Time `json:"create_time" gorm:"column:create_time;not null;default:CURRENT_TIMESTAMP;comment:创建时间"`
	UpdateTime time.Time `json:"update_time" gorm:"column:update_time;comment:更新时间"`
}

// TableName 指定表名
func (Tenant) TableName() string {
	return "sys_tenant"
}

// TenantConfig 租户配置模型
type TenantConfig struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	TenantID   uint           `gorm:"not null" json:"tenant_id"`       // 租户ID
	MaxUsers   int            `gorm:"default:10" json:"max_users"`     // 最大用户数
	MaxStorage int            `gorm:"default:1024" json:"max_storage"` // 最大存储空间(MB)
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (TenantConfig) TableName() string {
	return "sys_tenant_configs"
}
