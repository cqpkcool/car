package model

import (
	"time"
)

// ResultIqaInfoIQA信息
type ResultIqaInfo struct {
	IqaId                     *int       `json:"iqaId" gorm:"column:IQA_ID;primaryKey;comment:自增ID;"`
	VinCode                   string     `json:"vinCode" gorm:"column:VIN_CODE;comment:VIN码;"`
	TypeCode                  string     `json:"typeCode" gorm:"column:TYPE_CODE;comment:车型系列;"`
	CarCode                   string     `json:"carCode" gorm:"column:CAR_CODE;comment:车型型号;"`
	OptionCode                string     `json:"optionCode" gorm:"column:OPTION_CODE;comment:车型型号;"`
	AttributeCode             string     `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE;comment:车型状态;"`
	Iqa1                      string     `json:"iqa1" gorm:"column:IQA1;comment:喷油嘴1;"`
	Iqa2                      string     `json:"iqa2" gorm:"column:IQA2;comment:喷油嘴2;"`
	Iqa3                      string     `json:"iqa3" gorm:"column:IQA3;comment:喷油嘴3;"`
	Iqa4                      string     `json:"iqa4" gorm:"column:IQA4;comment:喷油嘴4;"`
	IqaScanning               string     `json:"iqaScanning" gorm:"column:IQA_Scanning;comment:IQA码;"`
	CreationDate              *time.Time `json:"creationDate" gorm:"column:CREATION_DATE;comment:该记录创建时间;type:date"`
	LastUpdateDate            *time.Time `json:"lastUpdateDate" gorm:"column:LAST_UPDATE_DATE;comment:最后更新时间;type:date"`
	Result                    string     `json:"result" gorm:"column:Result;comment:结果;"`
	Synced                    string     `json:"synced" gorm:"column:Synced;comment:同步标志;"`
	MaskFromV2                *time.Time `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:时间;type:date"`
	CPangusyncsourcetimestamp *time.Time `json:"cPangusyncsourcetimestamp" gorm:"column:C_PanguSyncSourceTimestamp;comment:时间;type:date"`
}

// ResultIqaInfoIQA信息
func (ResultIqaInfo) TableName() string {
	return "result_iqa_info"
}
