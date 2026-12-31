package config

import (
	"fmt"
	"mbs/internal/module/car/result_eol_info/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"strconv"

	"github.com/xuri/excelize/v2"
)

// SetCellValueAndStyle 设置单元格值并应用样式
func SetCellValueAndStyle(f *excelize.File, sheetName string, row int, param *model.ResultEolInfo, titles []string, styles *excel.ExcelStyle) error {
	rowStr := strconv.Itoa(row)

	// 定义单元格内容映射
	cellValues := []struct {
		value interface{}
	}{

		{value: convert.ConvertNilToEmptyString(param.Number)},
		{value: convert.ConvertNilToEmptyString(param.DjVin)},
		{value: convert.ConvertNilToEmptyString(param.DjCxxl)},
		{value: convert.ConvertNilToEmptyString(param.DjClxh)},
		{value: convert.ConvertNilToEmptyString(param.DjCxzt)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuName)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuType)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuId)},
		{value: convert.ConvertNilToEmptyString(param.DjResultFlag)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuPartNumber)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuHardwareNumber)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuSoftwarePartNumber)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuSoftwareNumber)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuTuid)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuProductionDate)},
		{value: convert.ConvertNilToEmptyString(param.DjEcuSupplier)},
		{value: convert.ConvertNilToEmptyString(param.DjStationCode)},
		{value: convert.ConvertNilToEmptyString(param.DjDeviceNumber)},
		{value: convert.ConvertNilToEmptyString(param.DjTestDate)},
		{value: convert.ConvertNilToEmptyString(param.DjPrintFlag)},
		{value: convert.ConvertNilToEmptyString(param.DjUpFlag)},
		{value: convert.ConvertNilToEmptyString(param.DjCDate)},
		{value: convert.ConvertNilToEmptyString(param.DjUDate)},
		{value: convert.ConvertNilToEmptyString(param.MesuploadFlag1)},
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
	sheetName := "ECU信息"
	titles := []string{"序号", "VIN码", "车型系列", "车型型号", "车型状态", "ECU名称", "ECU类型", "ECU序号", "检测结果", "零件号", "硬件版本", "软件号", "软件版本", "TUID", "产品日期", "供应商代码", "设备代码", "设备号", "测试时间", "打印标志", "上传标志", "时间", "时间", "标志"}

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
func FillExcelData(f *excelize.File, sheetName string, titles []string, params []*model.ResultEolInfo) error {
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
