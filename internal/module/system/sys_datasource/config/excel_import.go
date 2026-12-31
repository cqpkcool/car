package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"sys_datasource": map[string]interface{}{
		"sheet":    "数据源配置",
		"required": []string{"name","url","username","password"},
		"fields": map[string]map[string]interface{}{

			"id": {
				"name": "主键ID",
				"type": "*int64",
			},
			"name": {
				"name": "数据源名称",
				"type": "string",
			},
			"username": {
				"name": "数据库用户名",
				"type": "string",
			},
			"password": {
				"name": "数据库密码",
				"type": "string",
			},
			"status": {
				"name": "状态",
				"type": "*int8",
			},
			"tenant_id": {
				"name": "租户ID",
				"type": "*int64",
			},
			"created_time": {
				"name": "创建时间",
				"type": "*time.Time",
			},
			"updated_time": {
				"name": "更新时间",
				"type": "*time.Time",
			},
		},
	},
}
