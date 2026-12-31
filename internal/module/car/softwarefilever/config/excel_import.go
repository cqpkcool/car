package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"softwarefilever": map[string]interface{}{
		"sheet":    "软件版本",
		"required": []string{"Name","SoftwareFile","SoftwareFileName","Softwarever","Datetime"},
		"fields": map[string]map[string]interface{}{

			"SoftwareName": {
				"name": "软件名称",
				"type": "string",
			},
			"Name": {
				"name": "名称",
				"type": "string",
			},
			"SoftwareFileName": {
				"name": "软件文件名称",
				"type": "string",
			},
			"Softwarever": {
				"name": "该exe的版本",
				"type": "string",
			},
			"Instructions": {
				"name": "说明",
				"type": "string",
			},
			"Datetime": {
				"name": "时间",
				"type": "*time.Time",
			},
		},
	},
}
