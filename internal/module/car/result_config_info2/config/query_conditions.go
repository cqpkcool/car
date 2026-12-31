package config

import "mbs/internal/utils/convert"

// GetResultConfigInfo2QueryConditions 检测结果
func GetResultConfigInfo2QueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"id": {
					Field:    "ID",
					Operator: "=",
					Type:     "*int",
				},
				"vin": {
					Field:    "VIN",
					Operator: "like",
					Type:     "string",
				},
				"creationDate": {
					Field:    "CREATION_DATE",
					Type:     "*time.Time",
					StartKey: "creationDateStart",
					EndKey:   "creationDateEnd",
				},
				"typeCode": {
					Field:    "TYPE_CODE",
					Operator: "=",
					Type:     "string",
				},
				"carCode": {
					Field:    "CAR_CODE",
					Operator: "=",
					Type:     "string",
				},
				"optionCode": {
					Field:    "OPTION_CODE",
					Operator: "=",
					Type:     "string",
				},
				"attributeCode": {
					Field:    "ATTRIBUTE_CODE",
					Operator: "=",
					Type:     "string",
				},
				"ecuType": {
					Field:    "ECU_TYPE",
					Operator: "=",
					Type:     "string",
				},
				"ecuModel": {
					Field:    "ECU_MODEL",
					Operator: "=",
					Type:     "string",
				},
				"ecuResult": {
					Field:    "ECU_RESULT",
					Operator: "=",
					Type:     "string",
				},
				"ecuResultFlag": {
					Field:    "ECU_RESULT_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"ecuPartsCode": {
					Field:    "ECU_PARTS_CODE",
					Operator: "=",
					Type:     "string",
				},
				"ecuHandwareNumber": {
					Field:    "ECU_HANDWARE_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"ecuSoftwareNumber": {
					Field:    "ECU_SOFTWARE_NUMBER",
					Operator: "=",
					Type:     "string",
				},
				"ecuProductionData": {
					Field:    "ECU_PRODUCTION_DATA",
					Operator: "=",
					Type:     "string",
				},
				"ecuVendorCode": {
					Field:    "ECU_VENDOR_CODE",
					Operator: "=",
					Type:     "string",
				},
				"serverPosition": {
					Field:    "SERVER_POSITION",
					Operator: "=",
					Type:     "string",
				},
				"lastUpdateDate": {
					Field:    "LAST_UPDATE_DATE",
					Type:     "*time.Time",
					StartKey: "lastUpdateDateStart",
					EndKey:   "lastUpdateDateEnd",
				},
				"serverMesUpFlag": {
					Field:    "SERVER_MES_UP_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"localServerUpFlag": {
					Field:    "LOCAL_SERVER_UP_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"printFlag": {
					Field:    "PRINT_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"deviceType": {
					Field:    "DEVICE_TYPE",
					Operator: "=",
					Type:     "string",
				},
				"deviceId": {
					Field:    "DEVICE_ID",
					Operator: "=",
					Type:     "string",
				},
				"ecuCheckInfo": {
					Field:    "ECU_CHECK_INFO",
					Operator: "=",
					Type:     "string",
				},
			},
		},
	}
}
