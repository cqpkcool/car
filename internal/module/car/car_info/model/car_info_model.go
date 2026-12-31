package model

import (
	"time"
)

// CarInfo车架号
type CarInfo struct {
	DjVin                     string     `json:"djVin" gorm:"column:DJ_VIN;primaryKey;comment:车架号;"`
	DjCxxl                    string     `json:"djCxxl" gorm:"column:DJ_CXXL;comment:车型信息;"`
	DjClxh                    string     `json:"djClxh" gorm:"column:DJ_CLXH;comment:车型型号;"`
	DjCxzt                    string     `json:"djCxzt" gorm:"column:DJ_CXZT;comment:车型状态;"`
	DjDatetime                *time.Time `json:"djDatetime" gorm:"column:DJ_DATETIME;comment:时间;type:date"`
	AttributeCode             string     `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE;comment:定制编码;"`
	MaskFromV2                *time.Time `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:下载时间;type:date"`
	CPangusyncsourcetimestamp *time.Time `json:"cPangusyncsourcetimestamp" gorm:"column:C_PanguSyncSourceTimestamp;comment:创建时间;type:date"`
}

// CarInfo车架号
func (CarInfo) TableName() string {
	return "car_info"
}
