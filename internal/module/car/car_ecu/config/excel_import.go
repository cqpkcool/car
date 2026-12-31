package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"car_ecu": map[string]interface{}{
		"sheet":    "控制器",
		"required": []string{"add_id"},
		"fields": map[string]map[string]interface{}{

			"id": {
				"name": "序号",
				"type": "*int",
			},
			"TYPE_CODE": {
				"name": "车型系列",
				"type": "string",
			},
			"ECUType": {
				"name": "控制器",
				"type": "string",
			},
			"ECUName": {
				"name": "控制器",
				"type": "string",
			},
			"sort": {
				"name": "排序",
				"type": "*int",
			},
			"add_id": {
				"name": "添加序号",
				"type": "*int",
			},
			"add_time": {
				"name": "添加时间",
				"type": "*time.Time",
			},
		},
	},
}
