package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"ecuconfig": map[string]interface{}{
		"sheet":    "ECU配置",
		"required": []string{"id","TYPE_CODE","CAR_CODE","OPTION_CODE","ECUType","ECUName"},
		"fields": map[string]map[string]interface{}{

			"id": {
				"name": "序号",
				"type": "*int",
			},
			"TYPE_CODE": {
				"name": "车型系列",
				"type": "string",
			},
			"CAR_NAME": {
				"name": "车型名称",
				"type": "string",
			},
			"CAR_CODE": {
				"name": "车型型号",
				"type": "string",
			},
			"OPTION_CODE": {
				"name": "车型状态",
				"type": "string",
			},
			"ATTRIBUTE_CODE": {
				"name": "定制编码",
				"type": "string",
			},
			"DataTime": {
				"name": "时间",
				"type": "*time.Time",
			},
			"ECUType": {
				"name": "ECU类型",
				"type": "string",
			},
			"ECUName": {
				"name": "ECU名称",
				"type": "string",
			},
			"ECUConfig1": {
				"name": "配置字1",
				"type": "string",
			},
			"ECUConfig2": {
				"name": "配置字2",
				"type": "string",
			},
			"ECUConfig3": {
				"name": "配置字3",
				"type": "string",
			},
			"ECUConfig4": {
				"name": "配置字4",
				"type": "string",
			},
			"ECUConfig5": {
				"name": "配置字5",
				"type": "string",
			},
			"ECUConfig6": {
				"name": "配置字6",
				"type": "string",
			},
			"ECUConfig7": {
				"name": "配置字7",
				"type": "string",
			},
			"ECUConfig8": {
				"name": "配置字8",
				"type": "string",
			},
			"ECUConfig9": {
				"name": "配置字9",
				"type": "string",
			},
			"ECUConfig10": {
				"name": "配置字10",
				"type": "string",
			},
			"add_id": {
				"name": "添加ID",
				"type": "*int",
			},
			"_MASK_FROM_V2": {
				"name": "同步时间",
				"type": "*time.Time",
			},
			"C_PanguSyncSourceTimestamp": {
				"name": "同步时间",
				"type": "*time.Time",
			},
		},
	},
}
