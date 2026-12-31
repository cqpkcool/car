package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"stream": map[string]interface{}{
		"sheet":    "数据流",
		"required": []string{"ID","ECUtype","ECUName","PCode"},
		"fields": map[string]map[string]interface{}{

			"ID": {
				"name": "序号",
				"type": "*int",
			},
			"ECUtype": {
				"name": "ECU类型",
				"type": "string",
			},
			"ECUName": {
				"name": "ECU名称",
				"type": "string",
			},
			"PCode": {
				"name": "代码",
				"type": "string",
			},
			"PName": {
				"name": "名称",
				"type": "string",
			},
			"PUnit": {
				"name": "单位",
				"type": "string",
			},
			"PCommandType": {
				"name": "类型",
				"type": "string",
			},
			"PCommand": {
				"name": "命令",
				"type": "string",
			},
			"PFormula": {
				"name": "公式",
				"type": "string",
			},
			"PLower": {
				"name": "最小值",
				"type": "string",
			},
			"PUpper": {
				"name": "最大值",
				"type": "string",
			},
			"PSelect": {
				"name": "是否选择",
				"type": "string",
			},
			"PDefault": {
				"name": "默认",
				"type": "string",
			},
			"PCheck": {
				"name": "是否检测",
				"type": "string",
			},
			"_MASK_FROM_V2": {
				"name": "同步时间",
				"type": "*time.Time",
			},
		},
	},
}
