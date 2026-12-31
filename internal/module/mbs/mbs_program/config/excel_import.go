package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"mbs_program": map[string]interface{}{
		"sheet":    "节目制作",
		"required": []string{"program_name","program_content","user_id","tenant_id"},
		"fields": map[string]map[string]interface{}{

			"id": {
				"name": "标识符",
				"type": "*int",
			},
			"program_name": {
				"name": "节目的名称",
				"type": "string",
			},
			"user_id": {
				"name": "用户ID",
				"type": "*int",
			},
			"tenant_id": {
				"name": "租户ID",
				"type": "*int",
			},
			"create_time": {
				"name": "创建时间",
				"type": "*time.Time",
			},
			"update_time": {
				"name": "更新时间",
				"type": "*time.Time",
			},
		},
	},
}
