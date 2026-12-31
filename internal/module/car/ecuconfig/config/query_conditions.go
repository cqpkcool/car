package config

import "mbs/internal/utils/convert"

// GetEcuconfigQueryConditions ECU配置
func GetEcuconfigQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"id": {
				Field:    "id",
				Operator: "=",
				Type:     "*int",
			},
			"typeCode": {
				Field:    "TYPE_CODE",
				Operator: "=",
				Type:     "string",
			},
			"carName": {
				Field:    "CAR_NAME",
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
			"ecuconfig1": {
				Field:    "ECUConfig1",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig2": {
				Field:    "ECUConfig2",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig3": {
				Field:    "ECUConfig3",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig4": {
				Field:    "ECUConfig4",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig5": {
				Field:    "ECUConfig5",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig6": {
				Field:    "ECUConfig6",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig7": {
				Field:    "ECUConfig7",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig8": {
				Field:    "ECUConfig8",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig9": {
				Field:    "ECUConfig9",
				Operator: "=",
				Type:     "string",
			},
			"ecuconfig10": {
				Field:    "ECUConfig10",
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
