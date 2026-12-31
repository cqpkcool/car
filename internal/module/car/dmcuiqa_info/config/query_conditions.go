package config

import "mbs/internal/utils/convert"

// GetDmcuiqaInfoQueryConditions 电机码IQA码
func GetDmcuiqaInfoQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"carCode0": {
					Field:    "CAR_CODE",
					Operator: "=",
					Type:     "string",
				},
				"optionCode": {
					Field:    "OPTION_CODE",
					Operator: "=",
					Type:     "string",
				},
				"carCode": {
					Field:    "CarCode",
					Operator: "=",
					Type:     "string",
				},
				"carCode1": {
					Field:    "CarCode1",
					Operator: "=",
					Type:     "string",
				},
				"datetime": {
					Field:    "Datetime",
					Type:     "*time.Time",
					StartKey: "datetimeStart",
					EndKey:   "datetimeEnd",
				},
			},
		},
	}
}
