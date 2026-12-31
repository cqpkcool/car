package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"vehicletype": map[string]interface{}{
		"sheet":    "车型任务",
		"required": []string{"TYPE_CODE", "CAR_CODE", "OPTION_CODE", "ECUType", "ECUName", "DeviceType"},
		"fields": map[string]map[string]interface{}{

			"id": {
				"name": "序号",
				"type": "*int",
			},
			"CAR_NAME": {
				"name": "车型名称",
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
			"DataTime": {
				"name": "时间",
				"type": "*time.Time",
			},
			"ECUType": {
				"name": "控制器",
				"type": "string",
			},
			"ECUName": {
				"name": "控制器",
				"type": "string",
			},
			"DeviceType": {
				"name": "设备类型",
				"type": "string",
			},
			"DeviceName": {
				"name": "设备名称",
				"type": "string",
			},
			"CheckOrder": {
				"name": "检测顺序",
				"type": "string",
			},
			"CheckFlag": {
				"name": "检测标志",
				"type": "string",
			},
			"RegCode": {
				"name": "注册代码",
				"type": "string",
			},
			"RegInfo": {
				"name": "注册信息",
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
