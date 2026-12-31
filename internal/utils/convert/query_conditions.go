package convert

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// QueryOperator 定义查询操作符
type QueryOperator struct {
	Field    string // 数据库字段名
	Operator string // 操作符 (like, =, >, <, etc.，in)
	Type     string // 值类型 (string, int, float, etc.)
	StartKey string // 范围查询的开始值键名
	EndKey   string // 范围查询的结束值键名
	Logic    string `default:"AND"` // 逻辑运算符 (AND, OR)，默认为AND
}

// QueryGroup 定义查询组
type QueryGroup struct {
	Conditions map[string]QueryOperator
	JoinType   string // AND 或 OR
}

// GetWmOrderQueryConditions 订单表
func GetWmOrderQueryConditions() []QueryGroup {
	return []QueryGroup{
		{
			JoinType: "AND",
			Conditions: map[string]QueryOperator{
				"woNo": {
					Field:    "WO_NO",
					Operator: "=",
					Type:     "string",
					Logic:    "AND",
				},
				"usrId": {
					Field:    "USR_ID",
					Operator: "=",
					Type:     "*int",
					Logic:    "AND",
				},
				"ooIdCard": {
					Field:    "OO_ID_CARD",
					Operator: "=",
					Type:     "string",
					Logic:    "AND",
				},
				"contacter": {
					Field:    "CONTACTER",
					Operator: "=",
					Type:     "string",
					Logic:    "AND",
				},
				"contact": {
					Field:    "CONTACT",
					Operator: "=",
					Type:     "string",
					Logic:    "AND",
				},
				"incomeCall": {
					Field:    "INCOME_CALL",
					Operator: "=",
					Type:     "string",
					Logic:    "AND",
				},
			},
		},
	}
}

// buildSingleCondition 处理单个条件
func buildSingleCondition(field string, operator string, value interface{}, condType string) (string, []interface{}, error) {
	var clause string
	var values []interface{}

	switch condType {
	case "*int8":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*int":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*int16":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*int32":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*int64":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*uint":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*uint8":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*uint16":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*uint32":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*uint64":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*float32":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "*float64":
		if int8Value, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, int8Value)
		}
	case "string":
		if str, ok := value.(string); ok && str != "" {
			if operator == "like" {
				clause = fmt.Sprintf("%s LIKE ?", field)
				values = append(values, "%"+str+"%")
			} else {
				clause = fmt.Sprintf("%s %s ?", field, operator)
				values = append(values, str)
			}
		}
	case "int":
		if intValue, err := parseIntValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, intValue)
		}
	case "float":
		if floatValue, err := parseFloatValue(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, floatValue)
		}
	case "bool":
		if boolVal, ok := value.(bool); ok {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, boolVal)
		}
	case "datetime":
		if timeValue, err := parseDateTime(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, timeValue)
		}
	case "date":
		if dateValue, err := parseDate(value); err == nil {
			clause = fmt.Sprintf("%s %s ?", field, operator)
			values = append(values, dateValue)
		}
	}

	return clause, values, nil
}

// buildInCondition 处理IN条件
func buildInCondition(field string, value interface{}) (string, []interface{}, error) {
	var placeholders []string
	var values []interface{}

	switch vt := value.(type) {
	case []interface{}, []string, []int, []int64, []float64, []bool:
		slice := reflect.ValueOf(vt)
		if slice.Len() > 0 {
			placeholders = make([]string, slice.Len())
			for i := 0; i < slice.Len(); i++ {
				placeholders[i] = "?"
				values = append(values, slice.Index(i).Interface())
			}
		}
	case string:
		if vt != "" {
			items := strings.Split(vt, ",")
			placeholders = make([]string, len(items))
			for i, item := range items {
				placeholders[i] = "?"
				values = append(values, strings.TrimSpace(item))
			}
		}
	}

	if len(placeholders) > 0 {
		return fmt.Sprintf("%s IN (%s)", field, strings.Join(placeholders, ",")), values, nil
	}
	return "", nil, nil
}

// buildRangeCondition 处理范围查询
/*func buildRangeCondition(field string, startValue, endValue interface{}, condType string) (string, []interface{}, error) {
	var clause string
	var values []interface{}

	switch condType {
	case "datetime":
		start, err1 := parseDateTime(startValue)
		end, err2 := parseDateTime(endValue)
		if err1 == nil && err2 == nil {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		}
	case "date":
		start, err1 := parseDate(startValue)
		end, err2 := parseDate(endValue)
		if err1 == nil && err2 == nil {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		}
	case "int":
		start, err1 := parseIntValue(startValue)
		end, err2 := parseIntValue(endValue)
		if err1 == nil && err2 == nil {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		}
	case "float":
		start, err1 := parseFloatValue(startValue)
		end, err2 := parseFloatValue(endValue)
		if err1 == nil && err2 == nil {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		}
	case "*time.Time":
		{
			start, err1 := parseDateTime(startValue)
			end, err2 := parseDateTime(endValue)
			if err1 == nil && err2 == nil {
				clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
				values = append(values, start, end)
			}
		}
	}

	return clause, values, nil
}*/

func buildRangeCondition(field string, startValue, endValue interface{}, condType string) (string, []interface{}, error) {
	var clause string
	var values []interface{}

	switch condType {
	case "datetime", "*time.Time":
		start, errStart := parseDateTime(startValue)
		end, errEnd := parseDateTime(endValue)

		var hasStart, hasEnd bool
		if errStart == nil {
			hasStart = true
		}
		if errEnd == nil {
			hasEnd = true
		}

		if hasStart && hasEnd {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		} else if hasStart {
			clause = fmt.Sprintf("%s >= ?", field)
			values = append(values, start)
		} else if hasEnd {
			clause = fmt.Sprintf("%s <= ?", field)
			values = append(values, end)
		}

	case "date":
		start, errStart := parseDate(startValue)
		end, errEnd := parseDate(endValue)

		var hasStart, hasEnd bool
		if errStart == nil {
			hasStart = true
		}
		if errEnd == nil {
			hasEnd = true
		}

		if hasStart && hasEnd {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		} else if hasStart {
			clause = fmt.Sprintf("%s >= ?", field)
			values = append(values, start)
		} else if hasEnd {
			clause = fmt.Sprintf("%s <= ?", field)
			values = append(values, end)
		}

	case "int":
		start, errStart := parseIntValue(startValue)
		end, errEnd := parseIntValue(endValue)

		var hasStart, hasEnd bool
		if errStart == nil {
			hasStart = true
		}
		if errEnd == nil {
			hasEnd = true
		}

		if hasStart && hasEnd {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		} else if hasStart {
			clause = fmt.Sprintf("%s >= ?", field)
			values = append(values, start)
		} else if hasEnd {
			clause = fmt.Sprintf("%s <= ?", field)
			values = append(values, end)
		}

	case "float":
		start, errStart := parseFloatValue(startValue)
		end, errEnd := parseFloatValue(endValue)

		var hasStart, hasEnd bool
		if errStart == nil {
			hasStart = true
		}
		if errEnd == nil {
			hasEnd = true
		}

		if hasStart && hasEnd {
			clause = fmt.Sprintf("%s BETWEEN ? AND ?", field)
			values = append(values, start, end)
		} else if hasStart {
			clause = fmt.Sprintf("%s >= ?", field)
			values = append(values, start)
		} else if hasEnd {
			clause = fmt.Sprintf("%s <= ?", field)
			values = append(values, end)
		}
	}

	if clause == "" {
		return "", nil, fmt.Errorf("invalid or missing range values for field: %s", field)
	}

	return clause, values, nil
}

// BuildWhereConditions 构建WHERE条件
func BuildWhereConditions(paramMap *map[string]interface{}, groups []QueryGroup) (string, []interface{}, error) {
	if paramMap == nil || len(groups) == 0 {
		return "", nil, nil
	}

	var groupClauses []string
	var values []interface{}

	for _, group := range groups {
		var whereClauses []string

		for key, condition := range group.Conditions {
			var clause string
			var condValues []interface{}

			// 处理范围查询
			if condition.StartKey != "" && condition.EndKey != "" {
				startValue, hasStart := (*paramMap)[condition.StartKey]
				endValue, hasEnd := (*paramMap)[condition.EndKey]

				if (hasStart && startValue != nil) || (hasEnd && endValue != nil) {
					clause, condValues, _ = buildRangeCondition(condition.Field, startValue, endValue, condition.Type)
				}
			} else if v, ok := (*paramMap)[key]; ok && v != nil {
				// 处理IN条件
				if condition.Type == "in" {
					clause, condValues, _ = buildInCondition(condition.Field, v)
				} else {
					// 处理普通条件
					clause, condValues, _ = buildSingleCondition(condition.Field, condition.Operator, v, condition.Type)
				}
			}

			if clause != "" {
				values = append(values, condValues...)
				// 处理逻辑运算符，如果Logic为空则默认使用AND
				if len(whereClauses) > 0 {
					lastIdx := len(whereClauses) - 1
					logic := condition.Logic
					if logic == "" {
						logic = "AND"
					}
					whereClauses[lastIdx] = fmt.Sprintf("%s %s %s", whereClauses[lastIdx], strings.ToUpper(logic), clause)
				} else {
					whereClauses = append(whereClauses, clause)
				}
			}
		}

		if len(whereClauses) > 0 {
			groupClause := fmt.Sprintf("(%s)", strings.Join(whereClauses, fmt.Sprintf(" %s ", group.JoinType)))
			groupClauses = append(groupClauses, groupClause)
		}
	}

	if len(groupClauses) == 0 {
		return "", nil, nil
	}

	return strings.Join(groupClauses, " AND "), values, nil
}

// 定义一些常见的日期时间格式
var commonFormats = []string{
	time.RFC3339, // "2/XMLSchema/dateTime" format
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02T15:04",
	"2006-01-02",
	time.ANSIC,       // "Mon Jan _2 15:04:05 2006"
	time.UnixDate,    // "Mon Jan _2 15:04:05 MST 2006"
	time.RubyDate,    // "Mon Jan 02 15:04:05 -0700 2006"
	time.RFC822,      // "02 Jan 06 15:04 MST"
	time.RFC822Z,     // "02 Jan 06 15:04 -0700"
	time.RFC850,      // "Monday, 02-Jan-06 15:04:05 MST"
	time.RFC1123,     // "Mon, 02 Jan 2006 15:04:05 MST"
	time.RFC1123Z,    // "Mon, 02 Jan 2006 15:04:05 -0700"
	time.RFC3339Nano, // "2006-01-02T15:04:05.999999999Z07:00"
}

// parseDateTime 解析日期时间值
func parseDateTime(v interface{}) (time.Time, error) {
	switch vt := v.(type) {
	case time.Time:
		return vt, nil
	case string:
		if vt == "" {
			return time.Time{}, fmt.Errorf("empty datetime string")
		}
		vt = ToStringDateTime(vt)
		// 支持多种日期时间格式
		for _, format := range commonFormats {
			loc, _ := time.LoadLocation("Asia/Shanghai")
			if t, err := time.ParseInLocation(format, vt, loc); err == nil {
				return t, nil
			}
			/*if t, err := time.Parse(format, vt); err == nil {
				// 将时间转换为本地时区
				return t, nil
			}*/
		}
		return time.Time{}, fmt.Errorf("invalid datetime format")
	default:
		return time.Time{}, fmt.Errorf("unsupported datetime type")
	}
}

// parseDate 解析日期值
func parseDate(v interface{}) (time.Time, error) {
	switch vt := v.(type) {
	case time.Time:
		return vt, nil
	case string:
		if vt == "" {
			return time.Time{}, fmt.Errorf("empty date string")
		}
		// 支持多种日期格式
		formats := []string{
			"2006-01-02",
			"2006/01/02",
		}
		for _, format := range formats {
			if t, err := time.Parse(format, vt); err == nil {
				return t, nil
			}
		}
		return time.Time{}, fmt.Errorf("invalid date format")
	default:
		return time.Time{}, fmt.Errorf("unsupported date type")
	}
}

// parseIntValue 解析整数值
/*func parseIntValue(v interface{}) (int64, error) {
	switch vt := v.(type) {
	case int:
		return int64(vt), nil
	case int8:
		return int64(vt), nil
	case int16:
		return int64(vt), nil
	case int32:
		return int64(vt), nil
	case int64:
		return vt, nil
	case float64:
		return int64(vt), nil
	case string:
		if vt == "" {
			return 0, fmt.Errorf("empty string")
		}
		return strconv.ParseInt(vt, 10, 64)
	default:
		print(fmt.Sprintf("unsupported int type %s", vt))
		return 0, fmt.Errorf("unsupported int type")
	}
}*/

func parseIntValue(v interface{}) (int64, error) {
	if v == nil {
		return 0, fmt.Errorf("nil value")
	}

	// 如果是 *interface{} 或其他指针类型，尝试取值
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return 0, fmt.Errorf("nil pointer")
		}
		v = val.Elem().Interface()
		return parseIntValue(v) // 递归处理指向的实际值
	}

	switch vt := v.(type) {
	case int:
		return int64(vt), nil
	case int8:
		return int64(vt), nil
	case int16:
		return int64(vt), nil
	case int32:
		return int64(vt), nil
	case int64:
		return vt, nil

	case uint:
		return int64(vt), nil
	case uint8:
		return int64(vt), nil
	case uint16:
		return int64(vt), nil
	case uint32:
		return int64(vt), nil
	case uint64:
		if vt > uint64(^uint(0)>>1) { // 检查是否超出 int64 范围
			return 0, fmt.Errorf("value out of int64 range: %d", vt)
		}
		return int64(vt), nil

	case float32:
		return int64(vt), nil
	case float64:
		return int64(vt), nil

	case string:
		if vt == "" {
			return 0, fmt.Errorf("empty string")
		}
		i, err := strconv.ParseInt(vt, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid integer string: %s, error: %v", vt, err)
		}
		return i, nil

	default:
		return 0, fmt.Errorf("unsupported type: %s (%T)", reflect.TypeOf(v), v)
	}
}

// parseFloatValue 解析浮点值
func parseFloatValue(v interface{}) (float64, error) {
	switch vt := v.(type) {
	case float32:
		return float64(vt), nil
	case float64:
		return vt, nil
	case string:
		if vt == "" {
			return 0, fmt.Errorf("empty string")
		}
		return strconv.ParseFloat(vt, 64)
	default:
		return 0, fmt.Errorf("unsupported float type")
	}
}
