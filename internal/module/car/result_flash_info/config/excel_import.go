package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"result_flash_info": map[string]interface{}{
		"sheet":    "刷写结果",
		"required": []string{"M_ECU_VEHICLE_INFO_ID"},
		"fields": map[string]map[string]interface{}{

			"M_ECU_VEHICLE_INFO_ID": {
				"name": "序号",
				"type": "*int",
			},
			"M_VIN": {
				"name": "VIN码",
				"type": "string",
			},
			"M_SOFTWARE_NO": {
				"name": "软件号",
				"type": "string",
			},
			"M_FILE_NAME": {
				"name": "文件名",
				"type": "string",
			},
			"M_BRUSH_DATE": {
				"name": "刷写时间",
				"type": "*time.Time",
			},
			"M_BRUSH_RESULT": {
				"name": "结果",
				"type": "string",
			},
			"M_C_USERID": {
				"name": "用户",
				"type": "string",
			},
			"M_C_DATE": {
				"name": "创建时间",
				"type": "*time.Time",
			},
			"M_U_USERID": {
				"name": "用户",
				"type": "string",
			},
			"M_U_DATE": {
				"name": "更新时间",
				"type": "*time.Time",
			},
			"M_UPLOAD_FLAG": {
				"name": "标志",
				"type": "string",
			},
		},
	},
}
