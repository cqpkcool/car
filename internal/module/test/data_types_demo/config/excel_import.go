package config

// 初始化配置
var ConfigInfo = map[string]interface{}{
	"data_types_demo": map[string]interface{}{
		"sheet":    "数据类型的示例表",
		"required": []string{},
		"fields": map[string]map[string]interface{}{

			"id": {
				"name": "主键ID",
				"type": "*int",
			},
			"tiny_num": {
				"name": "小整数类型",
				"type": "*int8",
			},
			"small_num": {
				"name": "中等大小整数类型",
				"type": "*int16",
			},
			"medium_num": {
				"name": "中型整数类型",
				"type": "*int32",
			},
			"big_num": {
				"name": "大整数类型",
				"type": "*int64",
			},
			"float_num": {
				"name": "单精度浮点数类型",
				"type": "*float32",
			},
			"double_num": {
				"name": "双精度浮点数类型",
				"type": "*float64",
			},
			"decimal_num": {
				"name": "定点数类型",
				"type": "decimal.Decimal",
			},
			"char_col": {
				"name": "固定长度字符串",
				"type": "string",
			},
			"varchar_col": {
				"name": "可变长度字符串",
				"type": "string",
			},
			"varbinary_col": {
				"name": "可变长度二进制数据",
				"type": "string",
			},
			"date_col": {
				"name": "日期值",
				"type": "*time.Time",
			},
			"time_col": {
				"name": "时间值",
				"type": "typ.TimeType",
			},
			"year_col": {
				"name": "年份值",
				"type": "*int16",
			},
			"datetime_col": {
				"name": "日期时间",
				"type": "*time.Time",
			},
			"timestamp_col": {
				"name": "时间戳",
				"type": "*time.Time",
			},
			"json_col": {
				"name": "JSON格式数据类型",
				"type": "json.RawMessage",
			},
			"enum_col": {
				"name": "枚举类型",
				"type": "string",
			},
			"bit_col": {
				"name": "位字段类型",
				"type": "bool",
			},
			"point_col": {
				"name": "空间点类型",
				"type": "string",
			},
			"linestring_col": {
				"name": "线段类型",
				"type": "[]byte",
			},
			"polygon_col": {
				"name": "多边形类型",
				"type": "string",
			},
			"multipoint_col": {
				"name": "多个点组成的集合",
				"type": "string",
			},
			"multilinestring_col": {
				"name": "多条线组成的集合",
				"type": "string",
			},
			"multipolygon_col": {
				"name": "多个多边形组成的集合",
				"type": "[]byte",
			},
			"geometry_col": {
				"name": "通用几何类型",
				"type": "*time.Time",
			},
			"geometrycollection_col": {
				"name": "几何对象集合类型",
				"type": "*decimal.Decimal",
			},
		},
	},
}
