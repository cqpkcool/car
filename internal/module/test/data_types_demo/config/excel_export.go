package config

import (
	"fmt"
	"mbs/internal/module/test/data_types_demo/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"strconv"

	"github.com/xuri/excelize/v2"
)

// SetCellValueAndStyle 设置单元格值并应用样式
func SetCellValueAndStyle(f *excelize.File, sheetName string, row int, param *model.DataTypesDemo, titles []string, styles *excel.ExcelStyle) error {
	rowStr := strconv.Itoa(row)

	// 定义单元格内容映射
	cellValues := []struct {
		value interface{}
	}{

		{value: convert.ConvertNilToEmptyString(param.Id)},
		{value: convert.ConvertNilToEmptyString(param.TinyNum)},
		{value: convert.ConvertNilToEmptyString(param.SmallNum)},
		{value: convert.ConvertNilToEmptyString(param.MediumNum)},
		{value: convert.ConvertNilToEmptyString(param.BigNum)},
		{value: convert.ConvertNilToEmptyString(param.FloatNum)},
		{value: convert.ConvertNilToEmptyString(param.DoubleNum)},
		{value: convert.ConvertNilToEmptyString(param.DecimalNum)},
		{value: convert.ConvertNilToEmptyString(param.CharCol)},
		{value: convert.ConvertNilToEmptyString(param.VarcharCol)},
		{value: convert.ConvertNilToEmptyString(param.VarbinaryCol)},
		{value: convert.ConvertNilToEmptyString(param.DateCol)},
		{value: convert.ConvertNilToEmptyString(param.TimeCol)},
		{value: convert.ConvertNilToEmptyString(param.YearCol)},
		{value: convert.ConvertNilToEmptyString(param.DatetimeCol)},
		{value: convert.ConvertNilToEmptyString(param.TimestampCol)},
		{value: convert.ConvertNilToEmptyString(param.JsonCol)},
		{value: convert.ConvertNilToEmptyString(param.EnumCol)},
		{value: convert.ConvertNilToEmptyString(param.BitCol)},
		{value: convert.ConvertNilToEmptyString(param.PointCol)},
		{value: convert.ConvertNilToEmptyString(param.LinestringCol)},
		{value: convert.ConvertNilToEmptyString(param.PolygonCol)},
		{value: convert.ConvertNilToEmptyString(param.MultipointCol)},
		{value: convert.ConvertNilToEmptyString(param.MultilinestringCol)},
		{value: convert.ConvertNilToEmptyString(param.MultipolygonCol)},
		{value: convert.ConvertNilToEmptyString(param.GeometryCol)},
		{value: convert.ConvertNilToEmptyString(param.GeometrycollectionCol)},
	}

	// 设置每个单元格的值
	for i, cell := range cellValues {
		colLetter := excel.GetWidthColName(i)
		if err := f.SetCellValue(sheetName, colLetter+rowStr, cell.value); err != nil {
			return err
		}
	}

	// 应用数据行样式
	if err := f.SetCellStyle(sheetName, "A"+rowStr, excel.GetWidthColName(len(titles)-1)+rowStr, styles.DataStyle); err != nil {
		return err
	}

	return nil
}

// CreateAndConfigureExcel 创建并配置Excel文件
func CreateAndConfigureExcel() (*excelize.File, string, []string, error) {
	sheetName := "数据类型的示例表"
	titles := []string{"主键ID","小整数类型","中等大小整数类型","中型整数类型","大整数类型","单精度浮点数类型","双精度浮点数类型","定点数类型","固定长度字符串","可变长度字符串","可变长度二进制数据","日期值","时间值","年份值","日期时间","时间戳","JSON格式数据类型","枚举类型","位字段类型","空间点类型","线段类型","多边形类型","多个点组成的集合","多条线组成的集合","多个多边形组成的集合","通用几何类型","几何对象集合类型"}

	// 创建Excel文件
	f := excel.CreateExcelFile(sheetName)

	// 设置标题行
	if err := excel.SetHeaders(f, sheetName, titles); err != nil {
		return nil, "", nil, err
	}

	// 创建并应用样式
	if err := applyExcelStyles(f, sheetName, titles); err != nil {
		return nil, "", nil, err
	}

	return f, sheetName, titles, nil
}

// applyExcelStyles 应用Excel样式
func applyExcelStyles(f *excelize.File, sheetName string, titles []string) error {
	// 创建样式
	styles, err := excel.CreateDefaultStyles(f)
	if err != nil {
		return err
	}

	// 应用表头样式
	if err := excel.ApplyHeaderStyle(f, sheetName, styles.HeaderStyle, "A", excel.GetWidthColName(len(titles)-1)); err != nil {
		return err
	}

	// 设置列宽
	colWidths := calculateColumnWidths(titles)
	if err := excel.SetColumnWidths(f, sheetName, colWidths); err != nil {
		return err
	}

	// 冻结标题行
	if err := excel.FreezePane(f, sheetName, 1); err != nil {
		return err
	}

	return nil
}

// calculateColumnWidths 计算列宽
func calculateColumnWidths(titles []string) map[string]float64 {
	colWidths := make(map[string]float64, len(titles))
	for i := 0; i < len(titles); i++ {
		colLetter := excel.GetWidthColName(i)
		switch i {
		case 0:
			colWidths[colLetter] = 25 // 工单ID列
		default:
			colWidths[colLetter] = 30 // 其他列默认宽度
		}
	}
	return colWidths
}

// FillExcelData 填充Excel数据
func FillExcelData(f *excelize.File, sheetName string, titles []string, params []*model.DataTypesDemo) error {
	styles, err := excel.CreateDefaultStyles(f)
	if err != nil {
		return err
	}

	for i, param := range params {
		row := i + 2 // 从第2行开始（第1行是标题）
		if err := SetCellValueAndStyle(f, sheetName, row, param, titles, styles); err != nil {
			return fmt.Errorf("设置第%d行数据失败: %w", row, err)
		}
	}
	return nil
}
