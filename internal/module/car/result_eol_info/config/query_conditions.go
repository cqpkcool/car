package config

import "mbs/internal/utils/convert"

// GetResultEolInfoQueryConditions ECU信息
func GetResultEolInfoQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"number": {
					Field:    "NUMBER",
					Operator: "=",
					Type:     "*int",
				},
				"djVin": {
					Field:    "DJ_VIN",
					Operator: "like",
					Type:     "string",
				},
				"djCxxl": {
					Field:    "DJ_CXXL",
					Operator: "=",
					Type:     "string",
				},
				"djClxh": {
					Field:    "DJ_CLXH",
					Operator: "=",
					Type:     "string",
				},
				"djCxzt": {
					Field:    "DJ_CXZT",
					Operator: "=",
					Type:     "string",
				},
				"djEcuName": {
					Field:    "DJ_ECU_NAME",
					Operator: "=",
					Type:     "string",
				},
				"djEcuType": {
					Field:    "DJ_ECU_TYPE",
					Operator: "=",
					Type:     "string",
				},
				"djEcuId": {
					Field:    "DJ_ECU_ID",
					Operator: "=",
					Type:     "string",
				},
				"djResultFlag": {
					Field:    "DJ_RESULT_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"djEcuPartNumber": {
					Field:    "DJ_ECU_PART_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"djEcuHardwareNumber": {
					Field:    "DJ_ECU_HARDWARE_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"djEcuSoftwarePartNumber": {
					Field:    "DJ_ECU_SOFTWARE_PART_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"djEcuSoftwareNumber": {
					Field:    "DJ_ECU_SOFTWARE_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"djEcuTuid": {
					Field:    "DJ_ECU_TUID",
					Operator: "=",
					Type:     "string",
				},
				"djEcuProductionDate": {
					Field:    "DJ_ECU_PRODUCTION_DATE",
					Operator: "=",
					Type:     "string",
				},
				"djEcuSupplier": {
					Field:    "DJ_ECU_SUPPLIER",
					Operator: "=",
					Type:     "string",
				},
				"djStationCode": {
					Field:    "DJ_STATION_CODE",
					Operator: "=",
					Type:     "string",
				},
				"djDeviceNumber": {
					Field:    "DJ_DEVICE_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"djTestDate": {
					Field:    "DJ_TEST_DATE",
					Type:     "*time.Time",
					StartKey: "djTestDateStart",
					EndKey:   "djTestDateEnd",
				},
				"djPrintFlag": {
					Field:    "DJ_PRINT_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"djUpFlag": {
					Field:    "DJ_UP_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"djCDate": {
					Field:    "DJ_C_DATE",
					Type:     "*time.Time",
					StartKey: "djCDateStart",
					EndKey:   "djCDateEnd",
				},
				"djUDate": {
					Field:    "DJ_U_DATE",
					Type:     "*time.Time",
					StartKey: "djUDateStart",
					EndKey:   "djUDateEnd",
				},
				"mesuploadFlag1": {
					Field:    "MESUpload_Flag1",
					Operator: "=",
					Type:     "string",
				},
			},
		},
	}
}
