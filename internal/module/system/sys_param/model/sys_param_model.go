package model

import (
"time"

)

//  SysParam系统参数配置
type SysParam struct {

	ParamName         string     `json:"paramName" gorm:"column:param_name;comment:参数名称;"`
	ParamKey         string     `json:"paramKey" gorm:"column:param_key;primaryKey;comment:参数键名;"`
	ParamValue         string     `json:"paramValue" gorm:"column:param_value;comment:参数键值;"`
	CreateTime         *time.Time     `json:"createTime" gorm:"column:create_time;comment:创建时间;type:date"`
	UpdateTime         *time.Time     `json:"updateTime" gorm:"column:update_time;comment:更新时间;type:date"`
	Remark         string     `json:"remark" gorm:"column:remark;comment:备注;"`
}

// SysParam系统参数配置
func (SysParam) TableName() string {
	return "sys_param"
}
