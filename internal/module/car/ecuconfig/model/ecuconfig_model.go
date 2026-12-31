package model

import (
	"time"
)

// EcuconfigECU配置
type Ecuconfig struct {
	Id                        *int       `json:"id" gorm:"column:id;primaryKey;comment:序号;"`
	TypeCode                  string     `json:"typeCode" gorm:"column:TYPE_CODE;primaryKey;comment:车型系列;"`
	CarName                   string     `json:"carName" gorm:"column:CAR_NAME;comment:车型名称;"`
	CarCode                   string     `json:"carCode" gorm:"column:CAR_CODE;primaryKey;comment:车型型号;"`
	OptionCode                string     `json:"optionCode" gorm:"column:OPTION_CODE;primaryKey;comment:车型状态;"`
	AttributeCode             string     `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE;comment:定制编码;"`
	DataTime                  *time.Time `json:"dataTime" gorm:"column:DataTime;comment:时间;type:date;autoCreateTime"`
	Ecutype                   string     `json:"ecutype" gorm:"column:ECUType;primaryKey;comment:ECU类型;"`
	Ecuname                   string     `json:"ecuname" gorm:"column:ECUName;primaryKey;comment:ECU名称;"`
	Ecuconfig1                string     `json:"ecuconfig1" gorm:"column:ECUConfig1;comment:配置字1;"`
	Ecuconfig2                string     `json:"ecuconfig2" gorm:"column:ECUConfig2;comment:配置字2;"`
	Ecuconfig3                string     `json:"ecuconfig3" gorm:"column:ECUConfig3;comment:配置字3;"`
	Ecuconfig4                string     `json:"ecuconfig4" gorm:"column:ECUConfig4;comment:配置字4;"`
	Ecuconfig5                string     `json:"ecuconfig5" gorm:"column:ECUConfig5;comment:配置字5;"`
	Ecuconfig6                string     `json:"ecuconfig6" gorm:"column:ECUConfig6;comment:配置字6;"`
	Ecuconfig7                string     `json:"ecuconfig7" gorm:"column:ECUConfig7;comment:配置字7;"`
	Ecuconfig8                string     `json:"ecuconfig8" gorm:"column:ECUConfig8;comment:配置字8;"`
	Ecuconfig9                string     `json:"ecuconfig9" gorm:"column:ECUConfig9;comment:配置字9;"`
	Ecuconfig10               string     `json:"ecuconfig10" gorm:"column:ECUConfig10;comment:配置字10;"`
	AddId                     *int       `json:"addId" gorm:"column:add_id;comment:添加ID;"`
	MaskFromV2                *time.Time `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:同步时间;type:date"`
	CPangusyncsourcetimestamp *time.Time `json:"cPangusyncsourcetimestamp" gorm:"column:C_PanguSyncSourceTimestamp;comment:同步时间;type:date"`
}

// EcuconfigECU配置
func (Ecuconfig) TableName() string {
	return "ecuconfig"
}
