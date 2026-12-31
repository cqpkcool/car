package config

import (
	"fmt"
	"mbs/internal/module/car/e_obd/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"strconv"

	"github.com/xuri/excelize/v2"
)

// SetCellValueAndStyle 设置单元格值并应用样式
func SetCellValueAndStyle(f *excelize.File, sheetName string, row int, param *model.EObd, titles []string, styles *excel.ExcelStyle) error {
	rowStr := strconv.Itoa(row)

	// 定义单元格内容映射
	cellValues := []struct {
		value interface{}
	}{

		{value: convert.ConvertNilToEmptyString(param.Id)},
		{value: convert.ConvertNilToEmptyString(param.EiFlagId)},
		{value: convert.ConvertNilToEmptyString(param.VinCode)},
		{value: convert.ConvertNilToEmptyString(param.TypeCode)},
		{value: convert.ConvertNilToEmptyString(param.CarCode)},
		{value: convert.ConvertNilToEmptyString(param.OptionCode)},
		{value: convert.ConvertNilToEmptyString(param.AttributeCode)},
		{value: convert.ConvertNilToEmptyString(param.EvalCommunication)},
		{value: convert.ConvertNilToEmptyString(param.Obd)},
		{value: convert.ConvertNilToEmptyString(param.Odo)},
		{value: convert.ConvertNilToEmptyString(param.Ecalid)},
		{value: convert.ConvertNilToEmptyString(param.Ecvn)},
		{value: convert.ConvertNilToEmptyString(param.Acalid)},
		{value: convert.ConvertNilToEmptyString(param.Acvn)},
		{value: convert.ConvertNilToEmptyString(param.Ocalid)},
		{value: convert.ConvertNilToEmptyString(param.Ocvn)},
		{value: convert.ConvertNilToEmptyString(param.EvalObdFlag)},
		{value: convert.ConvertNilToEmptyString(param.Operator)},
		{value: convert.ConvertNilToEmptyString(param.Machinenumber)},
		{value: convert.ConvertNilToEmptyString(param.Testtime)},
		{value: convert.ConvertNilToEmptyString(param.UploadDate)},
		{value: convert.ConvertNilToEmptyString(param.SyncFlag)},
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
	sheetName := "OBD信息"
	titles := []string{"序号", "子ID", "VIN码", "车型系列", "车型型号", "车型状态", "定制编码", "通讯结果", "OBD类型", "里程", "CALID码", "CVN码", "预留", "预留", "预留", "预留", "检测结果", "操作员", "设备号", "测试时间", "上传时间", "同步标志", "MES上传标志"}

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
func FillExcelData(f *excelize.File, sheetName string, titles []string, params []*model.EObd) error {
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
