package config

import "mbs/internal/utils/convert"

// GetResultFlashInfoQueryConditions 刷写结果
func GetResultFlashInfoQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"mEcuVehicleInfoId": {
					Field:    "M_ECU_VEHICLE_INFO_ID",
					Operator: "=",
					Type:     "*int",
				},
				"mVin": {
					Field:    "M_VIN",
					Operator: "like",
					Type:     "string",
				},
				"mSoftwareNo": {
					Field:    "M_SOFTWARE_NO",
					Operator: "=",
					Type:     "string",
				},
				"mFileName": {
					Field:    "M_FILE_NAME",
					Operator: "=",
					Type:     "string",
				},
				"mBrushDate": {
					Field:    "M_BRUSH_DATE",
					Type:     "*time.Time",
					StartKey: "mBrushDateStart",
					EndKey:   "mBrushDateEnd",
				},
				"mBrushResult": {
					Field:    "M_BRUSH_RESULT",
					Operator: "=",
					Type:     "string",
				},
				"mCUserid": {
					Field:    "M_C_USERID",
					Operator: "=",
					Type:     "string",
				},
				"mCDate": {
					Field:    "M_C_DATE",
					Type:     "*time.Time",
					StartKey: "mCDateStart",
					EndKey:   "mCDateEnd",
				},
				"mUUserid": {
					Field:    "M_U_USERID",
					Operator: "=",
					Type:     "string",
				},
				"mUDate": {
					Field:    "M_U_DATE",
					Type:     "*time.Time",
					StartKey: "mUDateStart",
					EndKey:   "mUDateEnd",
				},
				"mUploadFlag": {
					Field:    "M_UPLOAD_FLAG",
					Operator: "=",
					Type:     "string",
				},
			},
		},
	}
}
