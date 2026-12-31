package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"e_obd": map[string]interface{}{
		"sheet":    "OBD信息",
		"required": []string{"ID", "VIN_CODE"},
		"fields": map[string]map[string]interface{}{

			"ID": {
				"name": "序号",
				"type": "*int",
			},
			"EI_FLAG_ID": {
				"name": "子ID",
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
				"name": "车型状态",
				"type": "string",
			},
			"ATTRIBUTE_CODE": {
				"name": "定制编码",
				"type": "string",
			},
			"EVAL_COMMUNICATION": {
				"name": "通讯结果",
				"type": "string",
			},
			"OBD": {
				"name": "OBD类型",
				"type": "*int",
			},
			"ODO": {
				"name": "里程",
				"type": "string",
			},
			"ECALID": {
				"name": "CALID码",
				"type": "string",
			},
			"ECVN": {
				"name": "CVN码",
				"type": "string",
			},
			"ACALID": {
				"name": "预留",
				"type": "string",
			},
			"ACVN": {
				"name": "预留",
				"type": "string",
			},
			"OCALID": {
				"name": "预留",
				"type": "string",
			},
			"OCVN": {
				"name": "预留",
				"type": "string",
			},
			"EVAL_OBD_FLAG": {
				"name": "检测结果",
				"type": "string",
			},
			"OPERATOR": {
				"name": "操作员",
				"type": "string",
			},
			"MACHINENUMBER": {
				"name": "设备号",
				"type": "string",
			},
			"TESTTIME": {
				"name": "测试时间",
				"type": "*time.Time",
			},
			"UPLOAD_DATE": {
				"name": "上传时间",
				"type": "*time.Time",
			},
			"SYNC_FLAG": {
				"name": "同步标志",
				"type": "*int8",
			},
			"MESUpload_Flag1": {
				"name": "MES上传标志",
				"type": "string",
			},
		},
	},
}
