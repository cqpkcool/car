package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"result_iqa_info": map[string]interface{}{
		"sheet":    "IQA信息",
		"required": []string{},
		"fields": map[string]map[string]interface{}{

			"IQA_ID": {
				"name": "自增ID",
				"type": "*int",
			},
			"VIN_CODE": {
				"name": "VIN码",
				"type": "string",
			},
			"TYPE_CODE": {
				"name": "车型系列",
				"type": "string",
			},
			"CAR_CODE": {
				"name": "车型型号",
				"type": "string",
			},
			"OPTION_CODE": {
				"name": "车型型号",
				"type": "string",
			},
			"ATTRIBUTE_CODE": {
				"name": "车型状态",
				"type": "string",
			},
			"IQA1": {
				"name": "喷油嘴1",
				"type": "string",
			},
			"IQA2": {
				"name": "喷油嘴2",
				"type": "string",
			},
			"IQA3": {
				"name": "喷油嘴3",
				"type": "string",
			},
			"IQA4": {
				"name": "喷油嘴4",
				"type": "string",
			},
			"IQA_Scanning": {
				"name": "IQA码",
				"type": "string",
			},
			"CREATION_DATE": {
				"name": "该记录创建时间",
				"type": "*time.Time",
			},
			"LAST_UPDATE_DATE": {
				"name": "最后更新时间",
				"type": "*time.Time",
			},
			"Result": {
				"name": "结果",
				"type": "string",
			},
			"Synced": {
				"name": "同步标志",
				"type": "string",
			},
			"_MASK_FROM_V2": {
				"name": "时间",
				"type": "*time.Time",
			},
			"C_PanguSyncSourceTimestamp": {
				"name": "时间",
				"type": "*time.Time",
			},
		},
	},
}
