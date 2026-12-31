package model

import (
	"time"
)

// DmcuiqaInfo电机码IQA码
type DmcuiqaInfo struct {
	CarCode0   string     `json:"carCode0" gorm:"column:CAR_CODE;primaryKey;comment:车辆型号;"`
	OptionCode string     `json:"optionCode" gorm:"column:OPTION_CODE;comment:车辆状态;"`
	CarCode    string     `json:"carCode" gorm:"column:CarCode;comment:编码类型;"`
	CarCode1   string     `json:"carCode1" gorm:"column:CarCode1;comment:预留编码类型;"`
	Datetime   *time.Time `json:"datetime" gorm:"column:Datetime;primaryKey;comment:时间;type:date"`
}

// DmcuiqaInfo电机码IQA码
func (DmcuiqaInfo) TableName() string {
	return "dmcuiqa_info"
}
