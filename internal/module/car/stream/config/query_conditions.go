package config

import "mbs/internal/utils/convert"

// GetStreamQueryConditions 数据流
func GetStreamQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"id": {
					Field:    "ID",
					Operator: "=",
					Type:     "*int",
				},
				"ecutype": {
					Field:    "ECUtype",
					Operator: "like",
					Type:     "string",
				},
				"ecuname": {
					Field:    "ECUName",
					Operator: "like",
					Type:     "string",
				},
				"pcode": {
					Field:    "PCode",
					Operator: "like",
					Type:     "string",
				},
				"pname": {
					Field:    "PName",
					Operator: "like",
					Type:     "string",
				},
				"punit": {
					Field:    "PUnit",
					Operator: "=",
					Type:     "string",
				},
				"pcommandType": {
					Field:    "PCommandType",
					Operator: "=",
					Type:     "string",
				},
				"pcommand": {
					Field:    "PCommand",
					Operator: "=",
					Type:     "string",
				},
				"pformula": {
					Field:    "PFormula",
					Operator: "=",
					Type:     "string",
				},
				"plower": {
					Field:    "PLower",
					Operator: "=",
					Type:     "string",
				},
				"pupper": {
					Field:    "PUpper",
					Operator: "=",
					Type:     "string",
				},
				"pselect": {
					Field:    "PSelect",
					Operator: "=",
					Type:     "string",
				},
				"pdefault": {
					Field:    "PDefault",
					Operator: "=",
					Type:     "string",
				},
				"pcheck": {
					Field:    "PCheck",
					Operator: "=",
					Type:     "string",
				},
				"maskFromV2": {
					Field:    "_MASK_FROM_V2",
					Operator: "=",
					Type:     "*time.Time",
				},
			},
		},
	}
}
