package config

import "mbs/internal/utils/convert"

// GetCarEcuQueryConditions 控制器
func GetCarEcuQueryConditions() *[]convert.QueryGroup {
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
					Operator: "like",
					Type:     "string",
				},
				"ecutype": {
					Field:    "ECUType",
					Operator: "like",
					Type:     "string",
				},
				"ecuname": {
					Field:    "ECUName",
					Operator: "like",
					Type:     "string",
				},
				"sort": {
					Field:    "sort",
					Operator: "=",
					Type:     "*int",
				},
				"addId": {
					Field:    "add_id",
					Operator: "=",
					Type:     "*int",
				},
				"addTime": {
					Field:    "add_time",
					Operator: "=",
					Type:     "*time.Time",
				},
			},
		},
	}
}
