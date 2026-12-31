package config

import "mbs/internal/utils/convert"

// GetSoftwarefileverQueryConditions 软件版本
func GetSoftwarefileverQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"softwareName": {
				Field:    "SoftwareName",
				Operator: "=",
				Type:     "string",
			},
			"name": {
				Field:    "Name",
				Operator: "=",
				Type:     "string",
			},
			"softwareFileName": {
				Field:    "SoftwareFileName",
				Operator: "=",
				Type:     "string",
			},
			"softwarever": {
				Field:    "Softwarever",
				Operator: "=",
				Type:     "string",
			},
			"instructions": {
				Field:    "Instructions",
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
