package config

import "mbs/internal/utils/convert"

// GetDataTypesDemoQueryConditions 数据类型的示例表
func GetDataTypesDemoQueryConditions() *[]convert.QueryGroup {
		return &[]convert.QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]convert.QueryOperator{

			"id": {
				Field:    "id",
				Operator: "=",
				Type:     "*int",
			},
			"tinyNum": {
				Field:    "tiny_num",
				Operator: "=",
				Type:     "*int8",
			},
			"smallNum": {
				Field:    "small_num",
				Operator: "=",
				Type:     "*int16",
			},
			"mediumNum": {
				Field:    "medium_num",
				Operator: "=",
				Type:     "*int32",
			},
			"bigNum": {
				Field:    "big_num",
				Operator: "=",
				Type:     "*int64",
			},
			"floatNum": {
				Field:    "float_num",
				Operator: "=",
				Type:     "*float32",
			},
			"doubleNum": {
				Field:    "double_num",
				Operator: "=",
				Type:     "*float64",
			},
			"decimalNum": {
				Field:    "decimal_num",
				Operator: "=",
				Type:     "decimal.Decimal",
			},
			"charCol": {
				Field:    "char_col",
				Operator: "=",
				Type:     "string",
			},
			"varcharCol": {
				Field:    "varchar_col",
				Operator: "=",
				Type:     "string",
			},
			"varbinaryCol": {
				Field:    "varbinary_col",
				Operator: "=",
				Type:     "string",
			},
			"dateCol": {
				Field:    "date_col",
				Type:     "*time.Time",
				StartKey: "dateColStart",
				EndKey:   "dateColEnd",
			},
			"timeCol": {
				Field:    "time_col",
				Type:     "typ.TimeType",
				StartKey: "timeColStart",
				EndKey:   "timeColEnd",
			},
			"yearCol": {
				Field:    "year_col",
				Type:     "*int16",
				StartKey: "yearColStart",
				EndKey:   "yearColEnd",
			},
			"datetimeCol": {
				Field:    "datetime_col",
				Type:     "*time.Time",
				StartKey: "datetimeColStart",
				EndKey:   "datetimeColEnd",
			},
			"timestampCol": {
				Field:    "timestamp_col",
				Operator: "=",
				Type:     "*time.Time",
			},
			"jsonCol": {
				Field:    "json_col",
				Operator: "=",
				Type:     "json.RawMessage",
			},
			"enumCol": {
				Field:    "enum_col",
				Operator: "=",
				Type:     "string",
			},
			"bitCol": {
				Field:    "bit_col",
				Operator: "=",
				Type:     "bool",
			},
			"pointCol": {
				Field:    "point_col",
				Operator: "=",
				Type:     "string",
			},
			"linestringCol": {
				Field:    "linestring_col",
				Operator: "=",
				Type:     "[]byte",
			},
			"polygonCol": {
				Field:    "polygon_col",
				Operator: "=",
				Type:     "string",
			},
			"multipointCol": {
				Field:    "multipoint_col",
				Operator: "=",
				Type:     "string",
			},
			"multilinestringCol": {
				Field:    "multilinestring_col",
				Operator: "=",
				Type:     "string",
			},
			"multipolygonCol": {
				Field:    "multipolygon_col",
				Operator: "=",
				Type:     "[]byte",
			},
			"geometryCol": {
				Field:    "geometry_col",
				Operator: "=",
				Type:     "*time.Time",
			},
			"geometrycollectionCol": {
				Field:    "geometrycollection_col",
				Operator: "=",
				Type:     "*decimal.Decimal",
			},
				},
			},
		}
}
