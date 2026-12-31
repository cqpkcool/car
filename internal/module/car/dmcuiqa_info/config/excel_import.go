package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"dmcuiqa_info": map[string]interface{}{
		"sheet":    "电机码IQA码",
		"required": []string{"CAR_CODE"},
		"fields": map[string]map[string]interface{}{

			"CAR_CODE": {
				"name": "车辆型号",
				"type": "string",
			},
			"OPTION_CODE": {
				"name": "车辆状态",
				"type": "string",
			},
			"CarCode": {
				"name": "编码类型",
				"type": "string",
			},
			"CarCode1": {
				"name": "预留编码类型",
				"type": "string",
			},
			"Datetime": {
				"name": "时间",
				"type": "*time.Time",
			},
		},
	},
}
