package config

import "mbs/internal/utils/convert"

// GetFlashInfoQueryConditions 刷写数据
func GetFlashInfoQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"mClxh": {
					Field:    "M_CLXH",
					Operator: "like",
					Type:     "string",
				},
				"mCxzt": {
					Field:    "M_CXZT",
					Operator: "like",
					Type:     "string",
				},
				"mSoftwareNo": {
					Field:    "M_SOFTWARE_NO",
					Operator: "like",
					Type:     "string",
				},
				"mHardwareNo": {
					Field:    "M_HARDWARE_NO",
					Operator: "like",
					Type:     "string",
				},
				"mEcuModel": {
					Field:    "M_ECU_MODEL",
					Operator: "like",
					Type:     "string",
				},
				"mFileName": {
					Field:    "M_FILE_NAME",
					Operator: "=",
					Type:     "string",
				},
				"mSupplier": {
					Field:    "M_SUPPLIER",
					Operator: "=",
					Type:     "string",
				},
				"mFilePath": {
					Field:    "M_FILE_PATH",
					Operator: "=",
					Type:     "string",
				},
				"mDownloadFlag": {
					Field:    "M_DOWNLOAD_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"mEcuVehicleId": {
					Field:    "M_ECU_VEHICLE_ID",
					Operator: "=",
					Type:     "string",
				},
				"mEnable": {
					Field:    "M_ENABLE",
					Operator: "=",
					Type:     "string",
				},
				"mUDate": {
					Field:    "M_U_DATE",
					Type:     "*time.Time",
					StartKey: "mUDateStart",
					EndKey:   "mUDateEnd",
				},
				"maskFromV2": {
					Field:    "_MASK_FROM_V2",
					Operator: "=",
					Type:     "*time.Time",
				},
				"cPangusyncsourcetimestamp": {
					Field:    "C_PanguSyncSourceTimestamp",
					Operator: "=",
					Type:     "*time.Time",
				},
			},
		},
	}
}
