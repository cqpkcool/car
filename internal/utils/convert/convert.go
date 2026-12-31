package convert

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/big"
	"mbs/internal/utils/response"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type OrmPriperty struct {
	JsonFieldName string       // JSON字段名
	FieldName     string       // 结构体字段名
	Column        string       // 数据库列名
	typ           reflect.Type // 字段类型
}

func GetOrmPriperty(orm interface{}) map[string]OrmPriperty {
	result := make(map[string]OrmPriperty)
	t := reflect.TypeOf(orm).Elem()
	// 遍历结构体的所有字段
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		// 获取json标签
		jsonTag := field.Tag.Get("json")
		jsonName := strings.Split(jsonTag, ",")[0]
		// 获取gorm标签
		gormTag := field.Tag.Get("gorm")
		columnName := ""
		// 解析gorm标签获取列名
		gormParts := strings.Split(gormTag, ";")
		for _, part := range gormParts {
			if strings.HasPrefix(part, "column:") {
				columnName = strings.TrimPrefix(part, "column:")
				break
			}
		}
		result[jsonName] = OrmPriperty{JsonFieldName: jsonName, FieldName: field.Name, Column: columnName, typ: field.Type}
	}
	return result
}

func ConvertMapTypeByOrm(json *map[string]interface{}, orm interface{}) (*map[string]interface{}, error) {
	ormPriperty := GetOrmPriperty(orm)
	for key, value := range *json {
		property, ok := ormPriperty[key]
		if !ok {
			continue
		}
		typ := property.typ
		convertValue, err := ConvertValueToFieldType(value, typ)
		if err != nil {
			return nil, err
		}
		(*json)[key] = convertValue
	}
	return json, nil
}

func ConvertMapTypeByOrmDbCol(json map[string]interface{}, orm interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	ormPriperty := GetOrmPriperty(orm)
	for key, value := range json {
		property, ok := ormPriperty[key]
		if !ok {
			continue
		}
		typ := property.typ
		convertValue, err := ConvertValueToFieldType(value, typ)
		if err != nil {
			return nil, err
		}
		result[property.Column] = convertValue
	}
	return result, nil
}

func isDateTimeFormat(s string) bool {
	// 支持的格式：
	// "2006-01-02T15:04"
	// "2006-01-02 15:04:05"
	// "2006-01-02 15:04"
	// "2006-01-02"
	pattern := `^\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2})?)?$`
	matched, _ := regexp.MatchString(pattern, s)
	return matched
}

func ToStringDateTime(s string) string {
	if isDateTimeFormat(s) {
		s = strings.ReplaceAll(s, "T", " ")
	}
	return s
}

func ConvertValueToFieldType(value interface{}, targetType reflect.Type) (interface{}, error) {
	// 处理空值情况
	if value == nil {
		return nil, nil
	}

	// 处理指针类型的字段
	if targetType.Kind() == reflect.Ptr {
		// 如果value是字符串类型，需要特殊处理
		if strValue, ok := value.(string); ok {
			// 如果字符串为空,返回nil
			if strValue == "" {
				return nil, nil
			}
			// 递归处理字符串值
			converted, err := ConvertStringToType(strValue, targetType.Elem())
			if err != nil {
				return nil, err
			}
			// 创建新的指针并设置值
			ptr := reflect.New(targetType.Elem())
			ptr.Elem().Set(reflect.ValueOf(converted))
			return ptr.Interface(), nil
		}
		// 检查value是否为nil
		v := reflect.ValueOf(value)
		if !v.IsValid() || (v.Kind() == reflect.Ptr && v.IsNil()) {
			return nil, nil
		}
		// 递归转换指针指向的类型
		converted, err := ConvertValueToFieldType(value, targetType.Elem())
		if err != nil {
			return nil, err
		}
		return converted, nil
	}

	// 根据目标类型进行相应的转换  typ.TimeType
	switch targetType.Kind() {
	case reflect.String:
		// 将任意类型转换为字符串
		result := fmt.Sprintf("%v", value)
		if isDateTimeFormat(result) {
			result = strings.ReplaceAll(result, "T", " ")
		}
		return result, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// 转换为对应位数的有符号整数
		intVal := ToInt64(value)
		switch targetType.Kind() {
		case reflect.Int:
			return int(intVal), nil
		case reflect.Int8:
			return int8(intVal), nil
		case reflect.Int16:
			return int16(intVal), nil
		case reflect.Int32:
			return int32(intVal), nil
		case reflect.Int64:
			return intVal, nil
		}

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		// 转换为对应位数的无符号整数
		intVal := ToInt64(value)
		if intVal < 0 {
			return nil, fmt.Errorf("cannot convert negative value to unsigned integer")
		}
		switch targetType.Kind() {
		case reflect.Uint:
			return uint(intVal), nil
		case reflect.Uint8:
			return uint8(intVal), nil
		case reflect.Uint16:
			return uint16(intVal), nil
		case reflect.Uint32:
			return uint32(intVal), nil
		case reflect.Uint64:
			return uint64(intVal), nil
		}

	case reflect.Float32, reflect.Float64:
		// 转换为浮点数
		var floatVal float64
		switch v := value.(type) {
		case float64:
			floatVal = v
		case float32:
			floatVal = float64(v)
		case int:
			floatVal = float64(v)
		case int64:
			floatVal = float64(v)
		case string:
			var err error
			floatVal, err = strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, fmt.Errorf("cannot convert string to float: %v", err)
			}
		default:
			return nil, fmt.Errorf("cannot convert %T to float", value)
		}
		// 根据目标类型返回float32或float64
		if targetType.Kind() == reflect.Float32 {
			return float32(floatVal), nil
		}
		return floatVal, nil

	case reflect.Bool:
		// 转换为布尔值
		switch v := value.(type) {
		case bool:
			return v, nil
		case string:
			return strconv.ParseBool(v)
		case int, int64, float64:
			// 数值类型：非零为true，零为false
			return v != 0, nil
		default:
			return nil, fmt.Errorf("cannot convert %T to bool", value)
		}

	case reflect.Struct:
		// 特殊处理time.Time类型
		if targetType == reflect.TypeOf(time.Time{}) {
			switch v := value.(type) {
			case time.Time:
				return v, nil
			case string:
				// 尝试多种时间格式解析，包括不带秒的格式
				for _, layout := range []string{
					time.RFC3339,       // "2006-01-02T15:04:05Z07:00"
					"2006-01-02T15:04", // 支持无秒的 ISO 格式（新增）
					"2006-01-02 15:04:05",
					"2006-01-02 15:04", // 支持无秒的普通格式（新增）
					"2006-01-02",
				} {
					if t, err := time.Parse(layout, v); err == nil {
						return t, nil
					}
				}
				return nil, fmt.Errorf("cannot parse time string: %v", v)
			default:
				return nil, fmt.Errorf("cannot convert %T to time.Time", value)
			}
		}
	}
	return value, nil
}

func ConvertStringToType(strValue string, targetType reflect.Type) (interface{}, error) {
	switch targetType.Kind() {
	case reflect.String:
		return strValue, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if strValue == "" {
			return 0, nil
		}
		val, err := strconv.ParseInt(strValue, 10, 64)
		if err != nil {
			return nil, err
		}
		// 根据目标类型返回对应的整数类型
		switch targetType.Kind() {
		case reflect.Int:
			return int(val), nil
		case reflect.Int8:
			return int8(val), nil
		case reflect.Int16:
			return int16(val), nil
		case reflect.Int32:
			return int32(val), nil
		case reflect.Int64:
			return val, nil
		}
	case reflect.Float32:
		if strValue == "" {
			return float32(0.0), nil
		}
		val, err := strconv.ParseFloat(strValue, 32)
		if err != nil {
			return nil, err
		}
		return float32(val), nil
	case reflect.Float64:
		if strValue == "" {
			return 0.0, nil
		}
		val, err := strconv.ParseFloat(strValue, 64)
		if err != nil {
			return nil, err
		}
		return val, nil
	case reflect.Bool:
		return strconv.ParseBool(strValue)
	case reflect.Struct:
		if targetType == reflect.TypeOf(time.Time{}) {
			for _, layout := range []string{time.RFC3339,
				"2006-01-02T15:04",
				"2006-01-02T15:04:05",
				"2006-01-02 15:04:05",
				"2006-01-02 15:04",
				"2006-01-02"} {
				if t, err := time.Parse(layout, strValue); err == nil {
					return t, nil
				}
			}
			return nil, fmt.Errorf("cannot parse time string: %v", strValue)
		}
	}
	return nil, fmt.Errorf("unsupported type conversion from string to %v", targetType)
}

func ConvertNilToEmptyString(value interface{}) string {
	if value == nil {
		return ""
	}

	// 获取值的反射类型
	v := reflect.ValueOf(value)

	// 如果是指针类型且为nil
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return ""
	}

	// 如果是指针类型但不为nil,获取其指向的值
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	// 处理时间类型
	if v.Type() == reflect.TypeOf(time.Time{}) {
		t := v.Interface().(time.Time)
		return t.Format("2006-01-02 15:04:05")
	}

	// 将值转换为字符串返回
	return fmt.Sprintf("%v", v.Interface())
}

// ToInt64 将任意类型转换为int64
func ToInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}

	switch value := v.(type) {
	case int:
		return int64(value)
	case int8:
		return int64(value)
	case int16:
		return int64(value)
	case int32:
		return int64(value)
	case int64:
		return value
	case uint:
		return int64(value)
	case uint8:
		return int64(value)
	case uint16:
		return int64(value)
	case uint32:
		return int64(value)
	case uint64:
		return int64(value)
	case float32:
		return int64(value)
	case float64:
		return int64(value)
	case string:
		// 尝试将字符串转换为int64
		if i, err := strconv.ParseInt(value, 10, 64); err == nil {
			return i
		}
		// 如果字符串包含小数点，尝试将其作为float64处理
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return int64(f)
		}
	}
	return 0
}

func GetContextInt64(c *gin.Context, key string) int64 {
	value, exists := c.Get(key)
	if !exists {
		response.Error(c, "未找到用户信息")
		return -1
	}
	return ToInt64(value)
}

func ExtractPrimaryKey(paramMap map[string]interface{}, primaryKeys ...string) (string, []interface{}, error) {
	if len(primaryKeys) == 0 {
		primaryKeys = []string{"id"} // 默认主键字段名
	}

	var conditions []string
	var values []interface{}
	var missingKeys []string

	// 检查所有主键字段
	for _, key := range primaryKeys {
		if v, ok := paramMap[key]; ok && v != nil {
			// 根据值的类型进行不同处理
			switch value := v.(type) {
			case string:
				if value != "" {
					conditions = append(conditions, key+" = ?")
					values = append(values, value)
					continue
				}
			case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
				if ToInt64(value) > 0 {
					conditions = append(conditions, key+" = ?")
					values = append(values, value)
					continue
				}
			default:
				// 其他类型，只要不为nil就接受
				conditions = append(conditions, key+" = ?")
				values = append(values, value)
				continue
			}
		}
		missingKeys = append(missingKeys, key)
	}
	if len(missingKeys) > 0 {
		return "", nil, errors.New("缺少必须的主键字段：" + strconv.Quote(strings.Join(missingKeys, ", ")))
	}
	return strings.Join(conditions, " AND "), values, nil
}

func ExtractID(paramMap map[string]interface{}, idFields ...string) (int64, error) {
	idField := "id" // 默认主键字段名
	if len(idFields) > 0 {
		idField = idFields[0]
	}

	if v, ok := paramMap[idField]; ok {
		id := ToInt64(v)
		if id <= 0 {
			return 0, errors.New("无效的ID值")
		}
		return id, nil
	}
	return 0, errors.New("缺少必须的ID字段")
}

func BuildUpdates(paramMap map[string]interface{}, skipFields ...string) map[string]interface{} {
	updates := make(map[string]interface{})
	skipMap := make(map[string]bool)

	// 将需要跳过的字段转换为map，便于查找
	for _, field := range skipFields {
		skipMap[field] = true
	}

	// 遍历参数map
	for key, value := range paramMap {
		if value == nil {
			continue
		}

		// 跳过指定字段
		if skipMap[key] {
			continue
		}

		// 将驼峰命名转换为下划线命名
		//dbField := CamelToSnake(key)
		//遍历modelType的结构体字段key的数据类型
		switch v := value.(type) {
		case string:
			if v != "" {
				updates[key] = v
			}
		case int:
			updates[key] = v
		case int32:
			updates[key] = v
		case int64:
			updates[key] = v
		case float64:
			updates[key] = v
		case time.Time:
			if !v.IsZero() {
				updates[key] = v
			}
		case *big.Rat:
			if v != nil {
				updates[key] = v
			}
		}
	}
	return updates
}

func GetDefaultPageInfo(queryMap *map[string]interface{}) *map[string]interface{} {
	result := make(map[string]interface{})
	// 设置默认值
	if _, ok := (*queryMap)["page"]; !ok {
		result["page"] = 1
	} else {
		// 将page转为整数，确保类型正确
		switch v := (*queryMap)["page"].(type) {
		case string:
			if page, err := strconv.Atoi(v); err == nil {
				result["page"] = page
			} else {
				result["page"] = 1
			}
		case float64:
			result["page"] = int(v)
		}
	}

	if _, ok := (*queryMap)["pageSize"]; !ok {
		result["pageSize"] = 10
	} else {
		// 将pageSize转为整数，确保类型正确
		switch v := (*queryMap)["pageSize"].(type) {
		case string:
			if pageSize, err := strconv.Atoi(v); err == nil {
				result["pageSize"] = pageSize
			} else {
				result["pageSize"] = 10
			}
		case float64:
			result["pageSize"] = int(v)
		}
	}
	return &result
}

func ExtractSearchCondition(data *map[string]interface{}, searchConditionKey string) *map[string]interface{} {
	result := make(map[string]interface{})
	if data == nil || searchConditionKey == "" {
		return &result
	}

	if sc, ok := (*data)[searchConditionKey].(map[string]interface{}); ok {
		result = sc
	}
	return &result
}

func GetNoPageQueryMap(searchCondition *map[string]interface{}) *map[string]interface{} {
	// 查询所有符合条件的数据（不分页）
	noPageQueryMap := make(map[string]interface{})
	for k, v := range *searchCondition {
		if k != "page" && k != "pageSize" {
			noPageQueryMap[k] = v
		}
	}

	// 添加一个很大的页面大小来获取所有数据
	noPageQueryMap["page"] = 1
	noPageQueryMap["pageSize"] = math.MaxInt64
	return &noPageQueryMap
}

func BuildOrderBy(paramMap *map[string]interface{}, defaultSort string) string {
	if sort, ok := (*paramMap)["sort"].(string); ok && sort != "" {
		if order, ok := (*paramMap)["order"].(string); ok && (order == "asc" || order == "desc") {
			return fmt.Sprintf("%s %s", sort, strings.ToUpper(order))
		}
		return sort
	}
	return defaultSort
}

// SnakeToCamel 将下划线分隔的字符串转换为驼峰命名
func SnakeToCamel(s string) string {
	// 先将字符串全部转为小写
	s = strings.ToLower(s)

	parts := strings.Split(s, "_")

	// 第一个部分保持小写
	result := parts[0]

	// 从第二个部分开始，每个部分的首字母大写
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			result += strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}

	return result
}

// ToInt 将任意类型转换为int类型
func ToInt(value interface{}) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		i, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("cannot convert string to int: %v", err)
		}
		return i, nil
	default:
		return 0, fmt.Errorf("unsupported type for int conversion: %T", value)
	}
}

// ToString 将任意类型转换为string类型
func toString(value interface{}) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case int:
		return strconv.Itoa(v), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case bool:
		return strconv.FormatBool(v), nil
	default:
		return "", fmt.Errorf("unsupported type for string conversion: %T", value)
	}
}

func ToString(value interface{}) string {
	result, err := toString(value)
	if err != nil {
		return ""
	}
	return result
}

// MustInt 将任意类型转换为int类型，如果转换失败则返回默认值0
func MustInt(value interface{}) int {
	i, _ := ToInt(value)
	return i
}

// Base64ToBytes 将Base64编码的字符串转换为字节数组
func Base64ToBytes(base64Str string) ([]byte, error) {
	if base64Str == "" {
		return nil, errors.New("base64字符串为空")
	}
	return base64.StdEncoding.DecodeString(base64Str)
}

// 主要用于JWT claims中的user_id、tenant_id等字段的类型转换
func ToUint(value interface{}) (uint64, error) {
	if value == nil {
		return 0, errors.New("值为空")
	}

	switch v := value.(type) {
	case float64:
		if v < 0 {
			return 0, errors.New("值不能为负数")
		}
		return uint64(v), nil
	case int:
		if v < 0 {
			return 0, errors.New("值不能为负数")
		}
		return uint64(v), nil
	case int64:
		if v < 0 {
			return 0, errors.New("值不能为负数")
		}
		return uint64(v), nil
	case uint:
		return uint64(v), nil
	case uint64:
		return v, nil
	case string:
		// 尝试将字符串转换为数字
		if i, err := strconv.ParseUint(v, 10, 32); err == nil {
			return uint64(i), nil
		}
		return 0, errors.New("无法将字符串转换为uint")
	default:
		return 0, fmt.Errorf("不支持的类型转换: %T", value)
	}
}
