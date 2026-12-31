package config

import "mbs/internal/utils/convert"

// GetResultIqaInfoQueryConditions IQA信息
func GetResultIqaInfoQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"iqaId": {
					Field:    "IQA_ID",
					Operator: "=",
					Type:     "*int",
				},
				"vinCode": {
					Field:    "VIN_CODE",
					Operator: "like",
					Type:     "string",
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
				"iqa1": {
					Field:    "IQA1",
					Operator: "=",
					Type:     "string",
				},
				"iqa2": {
					Field:    "IQA2",
					Operator: "=",
					Type:     "string",
				},
				"iqa3": {
					Field:    "IQA3",
					Operator: "=",
					Type:     "string",
				},
				"iqa4": {
					Field:    "IQA4",
					Operator: "=",
					Type:     "string",
				},
				"iqaScanning": {
					Field:    "IQA_Scanning",
					Operator: "=",
					Type:     "string",
				},
				"creationDate": {
					Field:    "CREATION_DATE",
					Type:     "*time.Time",
					StartKey: "creationDateStart",
					EndKey:   "creationDateEnd",
				},
				"lastUpdateDate": {
					Field:    "LAST_UPDATE_DATE",
					Type:     "*time.Time",
					StartKey: "lastUpdateDateStart",
					EndKey:   "lastUpdateDateEnd",
				},
				"result": {
					Field:    "Result",
					Operator: "=",
					Type:     "string",
				},
				"synced": {
					Field:    "Synced",
					Operator: "=",
					Type:     "string",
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
