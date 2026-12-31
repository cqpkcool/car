package config

import "mbs/internal/utils/convert"

// GetEObdQueryConditions OBD信息
func GetEObdQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"id": {
					Field:    "ID",
					Operator: "=",
					Type:     "*int",
				},
				"eiFlagId": {
					Field:    "EI_FLAG_ID",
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
				"evalCommunication": {
					Field:    "EVAL_COMMUNICATION",
					Operator: "=",
					Type:     "string",
				},
				"obd": {
					Field:    "OBD",
					Operator: "=",
					Type:     "*int",
				},
				"odo": {
					Field:    "ODO",
					Operator: "=",
					Type:     "string",
				},
				"ecalid": {
					Field:    "ECALID",
					Operator: "=",
					Type:     "string",
				},
				"ecvn": {
					Field:    "ECVN",
					Operator: "=",
					Type:     "string",
				},
				"acalid": {
					Field:    "ACALID",
					Operator: "=",
					Type:     "string",
				},
				"acvn": {
					Field:    "ACVN",
					Operator: "=",
					Type:     "string",
				},
				"ocalid": {
					Field:    "OCALID",
					Operator: "=",
					Type:     "string",
				},
				"ocvn": {
					Field:    "OCVN",
					Operator: "=",
					Type:     "string",
				},
				"evalObdFlag": {
					Field:    "EVAL_OBD_FLAG",
					Operator: "=",
					Type:     "string",
				},
				"operator": {
					Field:    "OPERATOR",
					Operator: "=",
					Type:     "string",
				},
				"machinenumber": {
					Field:    "MACHINENUMBER",
					Operator: "=",
					Type:     "string",
				},
				"testtime": {
					Field:    "TESTTIME",
					Type:     "*time.Time",
					StartKey: "testtimeStart",
					EndKey:   "testtimeEnd",
				},
				"uploadDate": {
					Field:    "UPLOAD_DATE",
					Type:     "*time.Time",
					StartKey: "uploadDateStart",
					EndKey:   "uploadDateEnd",
				},
				"syncFlag": {
					Field:    "SYNC_FLAG",
					Operator: "=",
					Type:     "*int8",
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
