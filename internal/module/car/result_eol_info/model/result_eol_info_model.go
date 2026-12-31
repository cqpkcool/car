package model

import (
	"time"
)

// ResultEolInfoECU信息
type ResultEolInfo struct {
	Number                  *int       `json:"number" gorm:"column:NUMBER;primaryKey;comment:序号;"`
	DjVin                   string     `json:"djVin" gorm:"column:DJ_VIN;comment:VIN码;"`
	DjCxxl                  string     `json:"djCxxl" gorm:"column:DJ_CXXL;comment:车型系列;"`
	DjClxh                  string     `json:"djClxh" gorm:"column:DJ_CLXH;comment:车型型号;"`
	DjCxzt                  string     `json:"djCxzt" gorm:"column:DJ_CXZT;comment:车型状态;"`
	DjEcuName               string     `json:"djEcuName" gorm:"column:DJ_ECU_NAME;comment:ECU名称;"`
	DjEcuType               string     `json:"djEcuType" gorm:"column:DJ_ECU_TYPE;comment:ECU类型;"`
	DjEcuId                 string     `json:"djEcuId" gorm:"column:DJ_ECU_ID;comment:ECU序号;"`
	DjResultFlag            string     `json:"djResultFlag" gorm:"column:DJ_RESULT_FLAG;comment:检测结果;"`
	DjEcuPartNumber         string     `json:"djEcuPartNumber" gorm:"column:DJ_ECU_PART_NUMBER;comment:零件号;"`
	DjEcuHardwareNumber     string     `json:"djEcuHardwareNumber" gorm:"column:DJ_ECU_HARDWARE_NUMBER;comment:硬件版本;"`
	DjEcuSoftwarePartNumber string     `json:"djEcuSoftwarePartNumber" gorm:"column:DJ_ECU_SOFTWARE_PART_NUMBER;comment:软件号;"`
	DjEcuSoftwareNumber     string     `json:"djEcuSoftwareNumber" gorm:"column:DJ_ECU_SOFTWARE_NUMBER;comment:软件版本;"`
	DjEcuTuid               string     `json:"djEcuTuid" gorm:"column:DJ_ECU_TUID;comment:TUID;"`
	DjEcuProductionDate     string     `json:"djEcuProductionDate" gorm:"column:DJ_ECU_PRODUCTION_DATE;comment:产品日期;"`
	DjEcuSupplier           string     `json:"djEcuSupplier" gorm:"column:DJ_ECU_SUPPLIER;comment:供应商代码;"`
	DjStationCode           string     `json:"djStationCode" gorm:"column:DJ_STATION_CODE;comment:设备代码;"`
	DjDeviceNumber          string     `json:"djDeviceNumber" gorm:"column:DJ_DEVICE_NUMBER;comment:设备号;"`
	DjTestDate              *time.Time `json:"djTestDate" gorm:"column:DJ_TEST_DATE;comment:测试时间;type:date"`
	DjPrintFlag             string     `json:"djPrintFlag" gorm:"column:DJ_PRINT_FLAG;comment:打印标志;"`
	DjUpFlag                string     `json:"djUpFlag" gorm:"column:DJ_UP_FLAG;comment:上传标志;"`
	DjCDate                 *time.Time `json:"djCDate" gorm:"column:DJ_C_DATE;comment:时间;type:date"`
	DjUDate                 *time.Time `json:"djUDate" gorm:"column:DJ_U_DATE;comment:时间;type:date"`
	MesuploadFlag1          string     `json:"mesuploadFlag1" gorm:"column:MESUpload_Flag1;comment:标志;"`
}

// ResultEolInfoECU信息
func (ResultEolInfo) TableName() string {
	return "result_eol_info"
}
