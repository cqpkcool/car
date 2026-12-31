package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"result_config_info2": map[string]interface{}{
		"sheet":    "检测结果",
		"required": []string{"ID", "VIN", "CREATION_DATE"},
		"fields": map[string]map[string]interface{}{

			"ID": {
				"name": "序号",
				"type": "*int",
			},
			"VIN": {
				"name": "VIN码",
				"type": "string",
			},
			"CREATION_DATE": {
				"name": "时间",
				"type": "*time.Time",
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
				"name": "车型状态",
				"type": "string",
			},
			"ATTRIBUTE_CODE": {
				"name": "定制编码",
				"type": "string",
			},
			"ECU_TYPE": {
				"name": "ECU类型",
				"type": "string",
			},
			"ECU_MODEL": {
				"name": "ECU名称",
				"type": "string",
			},
			"ECU_RESULT": {
				"name": "检测结果",
				"type": "string",
			},
			"ECU_RESULT_FLAG": {
				"name": "结果标志",
				"type": "string",
			},
			"ECU_PARTS_CODE": {
				"name": "零件号",
				"type": "string",
			},
			"ECU_HANDWARE_NUMBER": {
				"name": "硬件号",
				"type": "string",
			},
			"ECU_SOFTWARE_NUMBER": {
				"name": "软件号",
				"type": "string",
			},
			"ECU_PRODUCTION_DATA": {
				"name": "产品时间",
				"type": "string",
			},
			"ECU_VENDOR_CODE": {
				"name": "供应商代码",
				"type": "string",
			},
			"SERVER_POSITION": {
				"name": "工位",
				"type": "string",
			},
			"LAST_UPDATE_DATE": {
				"name": "时间",
				"type": "*time.Time",
			},
			"SERVER_MES_UP_FLAG": {
				"name": "服务器上传标志",
				"type": "string",
			},
			"LOCAL_SERVER_UP_FLAG": {
				"name": "本地上传标志",
				"type": "string",
			},
			"PRINT_FLAG": {
				"name": "打印标志",
				"type": "string",
			},
			"DEVICE_TYPE": {
				"name": "设备号",
				"type": "string",
			},
			"DEVICE_ID": {
				"name": "设备信息",
				"type": "string",
			},
			"ECU_CHECK_INFO": {
				"name": "检测结果信息",
				"type": "string",
			},
		},
	},
}
