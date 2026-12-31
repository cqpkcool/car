package excel

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExcelStyle 定义Excel样式结构
type ExcelStyle struct {
	HeaderStyle int
	DataStyle   int
}

// ImportStats Excel导入统计结构体
type ImportStats struct {
	TotalCount    int
	SuccessCount  int
	FailCount     int
	ErrorMessages []string
}

// ExcelConfig 定义Excel配置接口
type ExcelConfig interface {
	GetExpectedColumns() []string
	GetRequiredColumns() []string
}

// CreateExcelFile 创建一个新的Excel文件
func CreateExcelFile(sheetName string) *excelize.File {
	f := excelize.NewFile()
	f.SetSheetName("Sheet1", sheetName)
	return f
}

func GetExcelColName(i int) string {
	// 使用excelize提供的函数将列号转换为Excel列名
	colName, _ := excelize.ColumnNumberToName(i + 1) // 列号从1开始，所以加1
	return colName + "1"
}

func GetWidthColName(i int) string {
	// 使用excelize提供的函数将列号转换为Excel列名
	colName, _ := excelize.ColumnNumberToName(i + 1) // 列号从1开始，所以加1
	return colName
}

// SetHeaders 设置Excel表头
func SetHeaders(f *excelize.File, sheetName string, titles []string) error {
	for i, title := range titles {
		cell := GetExcelColName(i)
		if err := f.SetCellValue(sheetName, cell, title); err != nil {
			return err
		}
	}
	return nil
}

// CreateDefaultStyles 创建默认的Excel样式
func CreateDefaultStyles(f *excelize.File) (*ExcelStyle, error) {
	// 创建表头样式
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  11,
			Color: "000000",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"ffffff"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 2},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
			{Type: "right", Color: "000000", Style: 2},
		},
	})
	if err != nil {
		return nil, err
	}

	// 创建数据行样式
	dataStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: 10,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
			WrapText:   true,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 2},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
			{Type: "right", Color: "000000", Style: 2},
		},
	})
	if err != nil {
		return nil, err
	}

	return &ExcelStyle{
		HeaderStyle: headerStyle,
		DataStyle:   dataStyle,
	}, nil
}

// ApplyHeaderStyle 应用表头样式
func ApplyHeaderStyle(f *excelize.File, sheetName string, headerStyle int, startCol, endCol string) error {
	// 应用表头样式
	if err := f.SetCellStyle(sheetName, startCol+"1", endCol+"1", headerStyle); err != nil {
		return err
	}

	// 设置表头行高
	if err := f.SetRowHeight(sheetName, 1, 40.0); err != nil {
		return err
	}

	return nil
}

// SetColumnWidths 设置列宽
func SetColumnWidths(f *excelize.File, sheetName string, colWidths map[string]float64) error {
	for col, width := range colWidths {
		if err := f.SetColWidth(sheetName, col, col, width); err != nil {
			return err
		}
	}
	return nil
}

// FreezePane 冻结窗格
func FreezePane(f *excelize.File, sheetName string, rowCount int) error {
	return f.SetPanes(sheetName, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      rowCount,
		TopLeftCell: "A" + string(rune('1'+rowCount)),
		ActivePane:  "bottomLeft",
	})
}

// ConvertValueByType 根据目标字段类型转换字符串值
func ConvertValueByType(value string, fieldType reflect.Type) (interface{}, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	switch fieldType.Kind() {
	case reflect.String:
		return value, nil
	case reflect.Int:
		return strconv.Atoi(value)
	case reflect.Int8:
		val, err := strconv.ParseInt(value, 10, 8)
		return int8(val), err
	case reflect.Int16:
		val, err := strconv.ParseInt(value, 10, 16)
		return int16(val), err
	case reflect.Int32:
		val, err := strconv.ParseInt(value, 10, 32)
		return int32(val), err
	case reflect.Int64:
		return strconv.ParseInt(value, 10, 64)
	case reflect.Uint:
		val, err := strconv.ParseUint(value, 10, 0)
		return uint(val), err
	case reflect.Uint8:
		val, err := strconv.ParseUint(value, 10, 8)
		return uint8(val), err
	case reflect.Uint16:
		val, err := strconv.ParseUint(value, 10, 16)
		return uint16(val), err
	case reflect.Uint32:
		val, err := strconv.ParseUint(value, 10, 32)
		return uint32(val), err
	case reflect.Uint64:
		return strconv.ParseUint(value, 10, 64)
	case reflect.Float32:
		val, err := strconv.ParseFloat(value, 32)
		return float32(val), err
	case reflect.Float64:
		return strconv.ParseFloat(value, 64)
	case reflect.Bool:
		return strconv.ParseBool(value)
	case reflect.Struct:
		if fieldType == reflect.TypeOf(time.Time{}) {
			// 尝试多种时间格式
			formats := []string{
				"2006-01-02 15:04:05",
				"2006-01-02",
				"2006/01/02 15:04:05",
				"2006/01/02",
				"20060102150405",
				"20060102",
			}
			for _, format := range formats {
				if t, err := time.Parse(format, value); err == nil {
					return t, nil
				}
			}
			return nil, errors.New("不支持的时间格式")
		}
	}
	return nil, errors.New("不支持的数据类型")
}

// ConvertRowToStruct 将Excel行数据转换为结构体
func ConvertRowToStruct(row []string, titleMap map[string]int, titleFieldMap map[string]string, target interface{}) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return errors.New("目标必须是一个非空指针")
	}
	v = v.Elem()
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		if !fieldValue.CanSet() {
			continue
		}

		// 获取字段对应的Excel列标题
		excelTitle := field.Tag.Get("excel")
		if excelTitle == "" {
			excelTitle = field.Name
		}

		// 检查是否存在字段映射
		if mappedField, ok := titleFieldMap[excelTitle]; ok {
			excelTitle = mappedField
		}

		// 获取Excel列索引
		if colIdx, ok := titleMap[excelTitle]; ok && colIdx < len(row) {
			value := row[colIdx]
			if value == "" {
				continue
			}

			// 转换值
			converted, err := ConvertValueByType(value, field.Type)
			if err != nil {
				return errors.New(excelTitle + "转换失败: " + err.Error())
			}
			if converted == nil {
				continue
			}

			// 设置字段值
			fieldValue.Set(reflect.ValueOf(converted))
		}
	}

	return nil
}

// ValidateRequiredFields 验证必填字段
func ValidateRequiredFields(target interface{}, requiredFields []string) error {
	v := reflect.ValueOf(target)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	for _, fieldName := range requiredFields {
		field := v.FieldByName(fieldName)
		if !field.IsValid() {
			return errors.New("字段不存在: " + fieldName)
		}

		// 检查字段是否为空
		isEmpty := false
		switch field.Kind() {
		case reflect.String:
			isEmpty = field.String() == ""
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			isEmpty = field.Int() == 0
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			isEmpty = field.Uint() == 0
		case reflect.Float32, reflect.Float64:
			isEmpty = field.Float() == 0
		case reflect.Slice, reflect.Map:
			isEmpty = field.Len() == 0
		case reflect.Interface, reflect.Ptr:
			isEmpty = field.IsNil()
		}

		if isEmpty {
			return errors.New("必填字段为空: " + fieldName)
		}
	}

	return nil
}

// exportToBytes 将Excel文件导出为字节数组
func ExportToBytes(f *excelize.File) ([]byte, error) {
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("写入Excel文件失败: %w", err)
	}
	return buf.Bytes(), nil
}

// openExcelFile 打开Excel文件
func OpenExcelFile(fileData []byte) (*excelize.File, error) {
	excelFile, err := excelize.OpenReader(bytes.NewReader(fileData))
	if err != nil {
		if strings.Contains(err.Error(), "zip: not a valid zip file") {
			return nil, errors.New("文件格式错误：不是有效的Excel文件或文件已损坏")
		}
		return nil, err
	}
	return excelFile, nil
}

// GetSheetData 获取工作表数据
func GetSheetData(excelFile *excelize.File) ([][]string, error) {
	sheetList := excelFile.GetSheetList()
	if len(sheetList) == 0 {
		return nil, errors.New("Excel文件中没有工作表")
	}

	rows, err := excelFile.GetRows(sheetList[0])
	if err != nil {
		return nil, errors.New("读取Excel数据失败：" + err.Error())
	}

	if len(rows) < 2 {
		return nil, errors.New("Excel文件中没有数据")
	}

	return rows, nil
}

// NewImportStats 创建导入统计实例
func NewImportStats() *ImportStats {
	return &ImportStats{
		ErrorMessages: make([]string, 0),
	}
}

// AddError 添加错误信息
func (stats *ImportStats) AddError(rowNum int, errMsg string) {
	stats.FailCount++
	stats.ErrorMessages = append(stats.ErrorMessages, fmt.Sprintf("第%d行：%s", rowNum, errMsg))
}

// GetResult 获取导入结果
func (stats *ImportStats) GetResult() map[string]interface{} {
	stats.TotalCount = stats.SuccessCount + stats.FailCount
	return map[string]interface{}{
		"total":   stats.TotalCount,
		"success": stats.SuccessCount,
		"fail":    stats.FailCount,
		"errors":  stats.ErrorMessages,
	}
}

// GetFailResult 获取失败结果
func (stats *ImportStats) GetFailResult() map[string]interface{} {
	stats.TotalCount = stats.SuccessCount + stats.FailCount
	return map[string]interface{}{
		"total":   stats.TotalCount,
		"success": 0,
		"fail":    stats.TotalCount,
		"errors":  stats.ErrorMessages,
	}
}

// AddSuccess 添加成功计数
func (stats *ImportStats) AddSuccess() {
	stats.SuccessCount++
}

func GetCellName(col, row int) string {
	colName, _ := excelize.ColumnNumberToName(col)
	return fmt.Sprintf("%s%d", colName, row)
}
