package config

import "mbs/internal/utils/convert"

// GetDtcQueryConditions 故障码
func GetDtcQueryConditions() *[]convert.QueryGroup {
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
				Field:    "ECUType",
				Operator: "=",
				Type:     "string",
			},
			"ecuname": {
				Field:    "ECUName",
				Operator: "=",
				Type:     "string",
			},
			"dcode": {
				Field:    "DCode",
				Operator: "=",
				Type:     "string",
			},
			"dtccode": {
				Field:    "DTCCode",
				Operator: "=",
				Type:     "string",
			},
			"dtcdesc": {
				Field:    "DTCDesc",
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
