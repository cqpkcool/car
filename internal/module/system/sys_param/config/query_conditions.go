package config

import "mbs/internal/utils/convert"

// GetSysParamQueryConditions 系统参数配置
func GetSysParamQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"paramName": {
				Field:    "param_name",
				Operator: "=",
				Type:     "string",
			},
			"paramKey": {
				Field:    "param_key",
				Operator: "=",
				Type:     "string",
			},
			"paramValue": {
				Field:    "param_value",
				Operator: "=",
				Type:     "string",
			},
			"createTime": {
				Field:    "create_time",
				Type:     "*time.Time",
				StartKey: "createTimeStart",
				EndKey:   "createTimeEnd",
			},
			"updateTime": {
				Field:    "update_time",
				Type:     "*time.Time",
				StartKey: "updateTimeStart",
				EndKey:   "updateTimeEnd",
			},
			"remark": {
				Field:    "remark",
				Operator: "=",
				Type:     "string",
			},
				},
			},
		}
}
