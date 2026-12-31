package config

import "mbs/internal/utils/convert"

// GetCarInfoQueryConditions 车架号
func GetCarInfoQueryConditions() *[]convert.QueryGroup {
	return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

				"djVin": {
					Field:    "DJ_VIN",
					Operator: "like",
					Type:     "string",
				},
				"djCxxl": {
					Field:    "DJ_CXXL",
					Operator: "like",
					Type:     "string",
				},
				"djClxh": {
					Field:    "DJ_CLXH",
					Operator: "like",
					Type:     "string",
				},
				"djCxzt": {
					Field:    "DJ_CXZT",
					Operator: "like",
					Type:     "string",
				},
				"djDatetime": {
					Field:    "DJ_DATETIME",
					Type:     "*time.Time",
					StartKey: "djDatetimeStart",
					EndKey:   "djDatetimeEnd",
				},
				"attributeCode": {
					Field:    "ATTRIBUTE_CODE",
					Operator: "like",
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
