package config

import "mbs/internal/utils/convert"

// GetVehicletypeQueryConditions 车型任务
func GetVehicletypeQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"id": {
				Field:    "id",
				Operator: "=",
				Type:     "*int",
			},
			"carName": {
				Field:    "CAR_NAME",
				Operator: "=",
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
			"dataTime": {
				Field:    "DataTime",
				Type:     "*time.Time",
				StartKey: "dataTimeStart",
				EndKey:   "dataTimeEnd",
			},
			"ecutype": {
				Field:    "ECUType",
				Operator: "=",
				Type:     "string",
			},
			"ecuname": {
				Field:    "ECUName",
				Operator: "=",
				Type:     "string",
			},
			"deviceType": {
				Field:    "DeviceType",
				Operator: "=",
				Type:     "string",
			},
			"deviceName": {
				Field:    "DeviceName",
				Operator: "=",
				Type:     "string",
			},
			"checkOrder": {
				Field:    "CheckOrder",
				Operator: "=",
				Type:     "string",
			},
			"checkFlag": {
				Field:    "CheckFlag",
				Operator: "=",
				Type:     "string",
			},
			"regCode": {
				Field:    "RegCode",
				Operator: "=",
				Type:     "string",
			},
			"regInfo": {
				Field:    "RegInfo",
				Operator: "=",
				Type:     "string",
			},
			"addId": {
				Field:    "add_id",
				Operator: "=",
				Type:     "*int",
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
