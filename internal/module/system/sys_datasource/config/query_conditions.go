package config

import "mbs/internal/utils/convert"

// GetSysDatasourceQueryConditions 数据源配置
func GetSysDatasourceQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"id": {
				Field:    "id",
				Operator: "=",
				Type:     "*int64",
			},
			"name": {
				Field:    "name",
				Operator: "=",
				Type:     "string",
			},
			"username": {
				Field:    "username",
				Operator: "=",
				Type:     "string",
			},
			"password": {
				Field:    "password",
				Operator: "=",
				Type:     "string",
			},
			"status": {
				Field:    "status",
				Operator: "=",
				Type:     "*int8",
			},
			"tenantId": {
				Field:    "tenant_id",
				Operator: "=",
				Type:     "*int64",
			},
			"createdTime": {
				Field:    "created_time",
				Operator: "=",
				Type:     "*time.Time",
			},
			"updatedTime": {
				Field:    "updated_time",
				Operator: "=",
				Type:     "*time.Time",
			},
				},
			},
		}
}
