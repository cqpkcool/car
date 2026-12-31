package model

import (
"time"

)

//  SysDatasource数据源配置
type SysDatasource struct {

	Id         *int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement;comment:主键ID;"`
	Name         string     `json:"name" gorm:"column:name;comment:数据源名称;"`
	Url         string     `json:"url" gorm:"column:url;comment:连接URL;"`
	Username         string     `json:"username" gorm:"column:username;comment:数据库用户名;"`
	Password         string     `json:"password" gorm:"column:password;comment:数据库密码;"`
	Status         *int8     `json:"status" gorm:"column:status;comment:状态;"`
	TenantId         *int64     `json:"tenantId" gorm:"column:tenant_id;comment:租户ID;"`
	CreatedTime         *time.Time     `json:"createdTime" gorm:"column:created_time;comment:创建时间;type:date"`
	UpdatedTime         *time.Time     `json:"updatedTime" gorm:"column:updated_time;comment:更新时间;type:date"`
	Remark         string     `json:"remark" gorm:"column:remark;comment:备注信息;"`
}

// SysDatasource数据源配置
func (SysDatasource) TableName() string {
	return "sys_datasource"
}
