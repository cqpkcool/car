package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"sys_param": map[string]interface{}{
		"sheet":    "系统参数配置",
		"required": []string{"param_name","param_key"},
		"fields": map[string]map[string]interface{}{

			"param_name": {
				"name": "参数名称",
				"type": "string",
			},
			"param_key": {
				"name": "参数键名",
				"type": "string",
			},
			"param_value": {
				"name": "参数键值",
				"type": "string",
			},
			"create_time": {
				"name": "创建时间",
				"type": "*time.Time",
			},
			"update_time": {
				"name": "更新时间",
				"type": "*time.Time",
			},
			"remark": {
				"name": "备注",
				"type": "string",
			},
		},
	},
}
