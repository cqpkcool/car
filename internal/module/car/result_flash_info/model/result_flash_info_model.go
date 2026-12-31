package model

import (
"time"

)

//  ResultFlashInfo刷写结果
type ResultFlashInfo struct {

	MEcuVehicleInfoId         *int     `json:"mEcuVehicleInfoId" gorm:"column:M_ECU_VEHICLE_INFO_ID;primaryKey;comment:序号;"`
	MVin         string     `json:"mVin" gorm:"column:M_VIN;comment:VIN码;"`
	MSoftwareNo         string     `json:"mSoftwareNo" gorm:"column:M_SOFTWARE_NO;comment:软件号;"`
	MFileName         string     `json:"mFileName" gorm:"column:M_FILE_NAME;comment:文件名;"`
	MBrushDate         *time.Time     `json:"mBrushDate" gorm:"column:M_BRUSH_DATE;comment:刷写时间;type:date"`
	MBrushResult         string     `json:"mBrushResult" gorm:"column:M_BRUSH_RESULT;comment:结果;"`
	MCUserid         string     `json:"mCUserid" gorm:"column:M_C_USERID;comment:用户;"`
	MCDate         *time.Time     `json:"mCDate" gorm:"column:M_C_DATE;comment:创建时间;type:date"`
	MUUserid         string     `json:"mUUserid" gorm:"column:M_U_USERID;comment:用户;"`
	MUDate         *time.Time     `json:"mUDate" gorm:"column:M_U_DATE;comment:更新时间;type:date"`
	MUploadFlag         string     `json:"mUploadFlag" gorm:"column:M_UPLOAD_FLAG;comment:标志;"`
}

// ResultFlashInfo刷写结果
func (ResultFlashInfo) TableName() string {
	return "result_flash_info"
}
