package model

import (
	"time"
)

// FlashInfo刷写数据
type FlashInfo struct {
	MClxh                     string     `json:"mClxh" gorm:"column:M_CLXH;primaryKey;comment:车型型号;"`
	MCxzt                     string     `json:"mCxzt" gorm:"column:M_CXZT;primaryKey;comment:车型状态;"`
	MSoftwareNo               string     `json:"mSoftwareNo" gorm:"column:M_SOFTWARE_NO;comment:软件版本;"`
	MHardwareNo               string     `json:"mHardwareNo" gorm:"column:M_HARDWARE_NO;comment:硬件版本;"`
	MEcuModel                 string     `json:"mEcuModel" gorm:"column:M_ECU_MODEL;primaryKey;comment:控制器;"`
	MFileName                 string     `json:"mFileName" gorm:"column:M_FILE_NAME;comment:文件名称;"`
	MSupplier                 string     `json:"mSupplier" gorm:"column:M_SUPPLIER;comment:供应商;"`
	MFilePath                 string     `json:"mFilePath" gorm:"column:M_FILE_PATH;comment:文件目录;"`
	MDownloadFlag             string     `json:"mDownloadFlag" gorm:"column:M_DOWNLOAD_FLAG;comment:下载标志;"`
	MEcuVehicleId             string     `json:"mEcuVehicleId" gorm:"column:M_ECU_VEHICLE_ID;comment:ECUID;"`
	MEnable                   string     `json:"mEnable" gorm:"column:M_ENABLE;comment:标志;"`
	MUDate                    *time.Time `json:"mUDate" gorm:"column:M_U_DATE;comment:关系表更新时间;type:date"`
	MaskFromV2                *time.Time `json:"maskFromV2" gorm:"column:_MASK_FROM_V2;comment:同步时间;type:date"`
	CPangusyncsourcetimestamp *time.Time `json:"cPangusyncsourcetimestamp" gorm:"column:C_PanguSyncSourceTimestamp;comment:同步时间;type:date"`
}

// FlashInfo刷写数据
func (FlashInfo) TableName() string {
	return "flash_info"
}
