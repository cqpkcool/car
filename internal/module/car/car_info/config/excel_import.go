package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"car_info": map[string]interface{}{
		"sheet":    "车架号",
		"required": []string{"DJ_VIN", "DJ_CXXL", "DJ_CLXH", "DJ_CXZT", "DJ_DATETIME"},
		"fields": map[string]map[string]interface{}{

			"DJ_VIN": {
				"name": "车架号",
				"type": "string",
			},
			"DJ_CXXL": {
				"name": "车型信息",
				"type": "string",
			},
			"DJ_CLXH": {
				"name": "车型型号",
				"type": "string",
			},
			"DJ_CXZT": {
				"name": "车型状态",
				"type": "string",
			},
			"DJ_DATETIME": {
				"name": "时间",
				"type": "*time.Time",
			},
			"ATTRIBUTE_CODE": {
				"name": "定制编码",
				"type": "string",
			},
			"_MASK_FROM_V2": {
				"name": "下载时间",
				"type": "*time.Time",
			},
			"C_PanguSyncSourceTimestamp": {
				"name": "创建时间",
				"type": "*time.Time",
			},
		},
	},
}
