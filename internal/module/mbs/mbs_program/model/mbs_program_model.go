package model

import (
"time"

)

//  MbsProgram节目制作
type MbsProgram struct {

	Id         *int     `json:"id" gorm:"column:id;primaryKey;autoIncrement;comment:标识符;"`
	ProgramName         string     `json:"programName" gorm:"column:program_name;comment:节目的名称;"`
	ProgramContent         string     `json:"programContent" gorm:"column:program_content;comment:节目内容;"`
	UserId         *int     `json:"userId" gorm:"column:user_id;comment:用户ID;"`
	TenantId         *int     `json:"tenantId" gorm:"column:tenant_id;comment:租户ID;"`
	CreateTime         *time.Time     `json:"createTime" gorm:"column:create_time;comment:创建时间;type:date"`
	UpdateTime         *time.Time     `json:"updateTime" gorm:"column:update_time;comment:更新时间;type:date"`
}

// MbsProgram节目制作
func (MbsProgram) TableName() string {
	return "mbs_program"
}
