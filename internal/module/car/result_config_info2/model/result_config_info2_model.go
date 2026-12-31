package model

import (
	"time"
)

// ResultConfigInfo2检测结果
type ResultConfigInfo2 struct {
	Id                *int       `json:"id" gorm:"column:ID;primaryKey;comment:序号;"`
	Vin               string     `json:"vin" gorm:"column:VIN;primaryKey;comment:VIN码;"`
	CreationDate      *time.Time `json:"creationDate" gorm:"column:CREATION_DATE;primaryKey;comment:时间;type:date"`
	TypeCode          string     `json:"typeCode" gorm:"column:TYPE_CODE;comment:车型系列;"`
	CarCode           string     `json:"carCode" gorm:"column:CAR_CODE;comment:车型型号;"`
	OptionCode        string     `json:"optionCode" gorm:"column:OPTION_CODE;comment:车型状态;"`
	AttributeCode     string     `json:"attributeCode" gorm:"column:ATTRIBUTE_CODE;comment:定制编码;"`
	EcuType           string     `json:"ecuType" gorm:"column:ECU_TYPE;comment:ECU类型;"`
	EcuModel          string     `json:"ecuModel" gorm:"column:ECU_MODEL;comment:ECU名称;"`
	EcuResult         string     `json:"ecuResult" gorm:"column:ECU_RESULT;comment:检测结果;"`
	EcuResultFlag     string     `json:"ecuResultFlag" gorm:"column:ECU_RESULT_FLAG;comment:结果标志;"`
	EcuPartsCode      string     `json:"ecuPartsCode" gorm:"column:ECU_PARTS_CODE;comment:零件号;"`
	EcuHandwareNumber string     `json:"ecuHandwareNumber" gorm:"column:ECU_HANDWARE_NUMBER;comment:硬件号;"`
	EcuSoftwareNumber string     `json:"ecuSoftwareNumber" gorm:"column:ECU_SOFTWARE_NUMBER;comment:软件号;"`
	EcuProductionData string     `json:"ecuProductionData" gorm:"column:ECU_PRODUCTION_DATA;comment:产品时间;"`
	EcuVendorCode     string     `json:"ecuVendorCode" gorm:"column:ECU_VENDOR_CODE;comment:供应商代码;"`
	ServerPosition    string     `json:"serverPosition" gorm:"column:SERVER_POSITION;comment:工位;"`
	LastUpdateDate    *time.Time `json:"lastUpdateDate" gorm:"column:LAST_UPDATE_DATE;comment:时间;type:date"`
	ServerMesUpFlag   string     `json:"serverMesUpFlag" gorm:"column:SERVER_MES_UP_FLAG;comment:服务器上传标志;"`
	LocalServerUpFlag string     `json:"localServerUpFlag" gorm:"column:LOCAL_SERVER_UP_FLAG;comment:本地上传标志;"`
	PrintFlag         string     `json:"printFlag" gorm:"column:PRINT_FLAG;comment:打印标志;"`
	DeviceType        string     `json:"deviceType" gorm:"column:DEVICE_TYPE;comment:设备号;"`
	DeviceId          string     `json:"deviceId" gorm:"column:DEVICE_ID;comment:设备信息;"`
	EcuCheckInfo      string     `json:"ecuCheckInfo" gorm:"column:ECU_CHECK_INFO;comment:检测结果信息;"`
}

// ResultConfigInfo2检测结果
func (ResultConfigInfo2) TableName() string {
	return "result_config_info2"
}
