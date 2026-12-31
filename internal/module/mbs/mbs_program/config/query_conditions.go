package config

import "mbs/internal/utils/convert"

// GetMbsProgramQueryConditions 节目制作
func GetMbsProgramQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"id": {
				Field:    "id",
				Operator: "=",
				Type:     "*int",
			},
			"programName": {
				Field:    "program_name",
				Operator: "=",
				Type:     "string",
			},
			"userId": {
				Field:    "user_id",
				Operator: "=",
				Type:     "*int",
			},
			"tenantId": {
				Field:    "tenant_id",
				Operator: "=",
				Type:     "*int",
			},
			"roleId": {
				Field:    "role_id",
				Operator: "=",
				Type:     "*int",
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
				},
			},
		}
}
