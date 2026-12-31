package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"result_eol_info": map[string]interface{}{
		"sheet":    "ECU信息",
		"required": []string{"NUMBER"},
		"fields": map[string]map[string]interface{}{

			"NUMBER": {
				"name": "序号",
				"type": "*int",
			},
			"DJ_VIN": {
				"name": "VIN码",
				"type": "string",
			},
			"DJ_CXXL": {
				"name": "车型系列",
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
			"DJ_ECU_NAME": {
				"name": "ECU名称",
				"type": "string",
			},
			"DJ_ECU_TYPE": {
				"name": "ECU类型",
				"type": "string",
			},
			"DJ_ECU_ID": {
				"name": "ECU序号",
				"type": "string",
			},
			"DJ_RESULT_FLAG": {
				"name": "检测结果",
				"type": "string",
			},
			"DJ_ECU_PART_NUMBER": {
				"name": "零件号",
				"type": "string",
			},
			"DJ_ECU_HARDWARE_NUMBER": {
				"name": "硬件版本",
				"type": "string",
			},
			"DJ_ECU_SOFTWARE_PART_NUMBER": {
				"name": "软件号",
				"type": "string",
			},
			"DJ_ECU_SOFTWARE_NUMBER": {
				"name": "软件版本",
				"type": "string",
			},
			"DJ_ECU_TUID": {
				"name": "TUID",
				"type": "string",
			},
			"DJ_ECU_PRODUCTION_DATE": {
				"name": "产品日期",
				"type": "string",
			},
			"DJ_ECU_SUPPLIER": {
				"name": "供应商代码",
				"type": "string",
			},
			"DJ_STATION_CODE": {
				"name": "设备代码",
				"type": "string",
			},
			"DJ_DEVICE_NUMBER": {
				"name": "设备号",
				"type": "string",
			},
			"DJ_TEST_DATE": {
				"name": "测试时间",
				"type": "*time.Time",
			},
			"DJ_PRINT_FLAG": {
				"name": "打印标志",
				"type": "string",
			},
			"DJ_UP_FLAG": {
				"name": "上传标志",
				"type": "string",
			},
			"DJ_C_DATE": {
				"name": "时间",
				"type": "*time.Time",
			},
			"DJ_U_DATE": {
				"name": "时间",
				"type": "*time.Time",
			},
			"MESUpload_Flag1": {
				"name": "标志",
				"type": "string",
			},
		},
	},
}
