package typ

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

// TimeType 是一个自定义类型，用于处理MySQL的TIME类型
type TimeType string

// Scan 实现 sql.Scanner 接口，用于从数据库读取数据
func (t *TimeType) Scan(value interface{}) error {
	if value == nil {
		*t = ""
		return nil
	}

	switch v := value.(type) {
	case []byte:
		*t = TimeType(v)
	case string:
		*t = TimeType(v)
	case time.Time:
		// 如果是time.Time类型，只保留时间部分
		*t = TimeType(v.Format("15:04:05"))
	default:
		return fmt.Errorf("无法将 %T 转换为 TimeType", value)
	}

	return nil
}

// Value 实现 driver.Valuer 接口，用于向数据库写入数据
func (t TimeType) Value() (driver.Value, error) {
	if t == "" {
		return nil, nil
	}
	return string(t), nil
}

// MarshalJSON 实现json.Marshaler接口
func (t TimeType) MarshalJSON() ([]byte, error) {
	if t == "" {
		return []byte(`""`), nil
	}
	return []byte(fmt.Sprintf(`"%s"`, t)), nil
}

// UnmarshalJSON 实现json.Unmarshaler接口
func (t *TimeType) UnmarshalJSON(data []byte) error {
	str := string(data)
	str = strings.Trim(str, `"`)
	if str == "null" || str == "" {
		*t = ""
		return nil
	}
	*t = TimeType(str)
	return nil
}
