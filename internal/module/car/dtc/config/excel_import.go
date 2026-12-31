package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"dtc": map[string]interface{}{
		"sheet":    "故障码",
		"required": []string{"ID","ECUType","ECUName","DCode"},
		"fields": map[string]map[string]interface{}{

			"ID": {
				"name": "序号",
				"type": "*int",
			},
			"ECUType": {
				"name": "ECU类型",
				"type": "string",
			},
			"ECUName": {
				"name": "ECU名称",
				"type": "string",
			},
			"DCode": {
				"name": "编码",
				"type": "string",
			},
			"DTCCode": {
				"name": "DTC编码",
				"type": "string",
			},
			"DTCDesc": {
				"name": "故障描述",
				"type": "string",
			},
			"_MASK_FROM_V2": {
				"name": "时间",
				"type": "*time.Time",
			},
		},
	},
}
