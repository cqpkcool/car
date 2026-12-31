package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"flash_info": map[string]interface{}{
		"sheet":    "刷写数据",
		"required": []string{"M_CLXH", "M_CXZT", "M_ECU_MODEL", "M_ECU_VEHICLE_ID"},
		"fields": map[string]map[string]interface{}{

			"M_CLXH": {
				"name": "车型型号",
				"type": "string",
			},
			"M_CXZT": {
				"name": "车型状态",
				"type": "string",
			},
			"M_SOFTWARE_NO": {
				"name": "软件版本",
				"type": "string",
			},
			"M_HARDWARE_NO": {
				"name": "硬件版本",
				"type": "string",
			},
			"M_ECU_MODEL": {
				"name": "控制器",
				"type": "string",
			},
			"M_FILE_NAME": {
				"name": "文件名称",
				"type": "string",
			},
			"M_SUPPLIER": {
				"name": "供应商",
				"type": "string",
			},
			"M_FILE_PATH": {
				"name": "文件目录",
				"type": "string",
			},
			"M_DOWNLOAD_FLAG": {
				"name": "下载标志",
				"type": "string",
			},
			"M_ECU_VEHICLE_ID": {
				"name": "ECUID",
				"type": "string",
			},
			"M_ENABLE": {
				"name": "标志",
				"type": "string",
			},
			"M_U_DATE": {
				"name": "关系表更新时间",
				"type": "*time.Time",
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
