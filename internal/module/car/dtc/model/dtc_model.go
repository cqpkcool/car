package model

import (
"time"

)

//  Dtc故障码
type Dtc struct {

	Id         *int     `json:"id" gorm:"column:ID;primaryKey;comment:序号;"`
	Ecutype         string     `json:"ecutype" gorm:"column:ECUType;primaryKey;comment:ECU类型;"`
	Ecuname         string     `json:"ecuname" gorm:"column:ECUName;primaryKey;comment:ECU名称;"`
	Dcode         string     `json:"dcode" gorm:"column:DCode;primaryKey;comment:编码;"`
	Dtccode         string     `json:"dtccode" gorm:"column:DTCCode;comment:DTC编码;"`
	Dtcdesc         string     `json:"dtcdesc" gorm:"column:DTCDesc;comment:故障描述;"`
	MaskFromV2         *time.Time     `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:时间;type:date"`
}

// Dtc故障码
func (Dtc) TableName() string {
	return "dtc"
}
