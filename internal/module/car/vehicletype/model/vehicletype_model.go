package model

import (
	"time"
)

// Vehicletype车型任务
type Vehicletype struct {
	Id                        *int       `json:"id" gorm:"column:id;primaryKey;autoIncrement;comment:序号;"`
	CarName                   string     `json:"carName" gorm:"column:CAR_NAME;comment:车型名称;"`
	TypeCode                  string     `json:"typeCode" gorm:"column:TYPE_CODE;primaryKey;comment:车型系列;"`
	CarCode                   string     `json:"carCode" gorm:"column:CAR_CODE;primaryKey;comment:车型型号;"`
	OptionCode                string     `json:"optionCode" gorm:"column:OPTION_CODE;primaryKey;comment:车型状态;"`
	AttributeCode             string     `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE;comment:定制编码;"`
	DataTime                  *time.Time `json:"dataTime" gorm:"column:DataTime;comment:时间;type:date"`
	Ecutype                   string     `json:"ecutype" gorm:"column:ECUType;primaryKey;comment:控制器;"`
	Ecuname                   string     `json:"ecuname" gorm:"column:ECUName;primaryKey;comment:控制器;"`
	DeviceType                string     `json:"deviceType" gorm:"column:DeviceType;primaryKey;comment:设备类型;"`
	DeviceName                string     `json:"deviceName" gorm:"column:DeviceName;comment:设备名称;"`
	CheckOrder                string     `json:"checkOrder" gorm:"column:CheckOrder;comment:检测顺序;"`
	CheckFlag                 string     `json:"checkFlag" gorm:"column:CheckFlag;comment:检测标志;"`
	RegCode                   string     `json:"regCode" gorm:"column:RegCode;comment:注册代码;"`
	RegInfo                   string     `json:"regInfo" gorm:"column:RegInfo;comment:注册信息;"`
	AddId                     *int       `json:"addId" gorm:"column:add_id;comment:添加ID;"`
	MaskFromV2                *time.Time `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:同步时间;type:date"`
	CPangusyncsourcetimestamp *time.Time `json:"cPangusyncsourcetimestamp" gorm:"column:C_PanguSyncSourceTimestamp;comment:同步时间;type:date"`
}

// Vehicletype车型任务
func (Vehicletype) TableName() string {
	return "vehicletype"
}

// VehicletypeWithEcu 车型任务与ECU联表查询结果
type VehicletypeWithEcu struct {
	Id             *int   `json:"id" gorm:"column:id"`
	CarName        string `json:"carName" gorm:"column:CAR_NAME"`
	TypeCode       string `json:"typeCode" gorm:"column:TYPE_CODE"`
	CarCode        string `json:"carCode" gorm:"column:CAR_CODE"`
	OptionCode     string `json:"optionCode" gorm:"column:OPTION_CODE"`
	AttributeCode  string `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE"`
	CarEcuTypeCode string `json:"carEcuTypeCode" gorm:"column:car_ecu_type_code"`
	CarEcuType     string `json:"carEcuType" gorm:"column:car_ecu_type"`
	CarEcuName     string `json:"carEcuName" gorm:"column:car_ecu_name"`
}

type Options struct {
	Label string `json:"label" gorm:"column:label"`
	Value string `json:"value" gorm:"column:value"`
}
