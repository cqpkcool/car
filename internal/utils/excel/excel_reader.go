package excel

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// SaveCallback 定义保存数据的回调函数类型
type SaveCallback func(tableName string, data map[string]interface{}) error

// ParseExcelFile 根据配置解析Excel文件
func ParseExcelFile(fileContent []byte, cfg map[string]interface{}, saveCallback SaveCallback) (map[string][]map[string]interface{}, []byte, error) {
	return ParseExcelFileTenantId(fileContent, cfg, saveCallback)
}

func ParseExcelFileTenantId(fileContent []byte, cfg map[string]interface{}, saveCallback SaveCallback, noRequiredFields ...string) (map[string][]map[string]interface{}, []byte, error) {
	xlFile, err := excelize.OpenReader(bytes.NewReader(fileContent))
	if err != nil {
		return nil, nil, fmt.Errorf("打开Excel文件失败: %w", err)
	}
	defer xlFile.Close()

	sheetData := make(map[string][]map[string]interface{})
	hasSaveErrors := false

	// 解析工作表数据
	sheetConfigs := getSheetConfigs(cfg)

	for sheetName, sheetCfg := range sheetConfigs {
		data, err := parseSheet(xlFile, sheetCfg, noRequiredFields...)
		if err != nil {
			return nil, nil, fmt.Errorf("解析工作表 %s 失败: %w", sheetName, err)
		}

		// 如果提供了保存回调函数，则对每条数据执行保存操作
		if saveCallback != nil {
			tableName := sheetName
			if tn, ok := sheetCfg["tableName"].(string); ok {
				tableName = tn
			}

			sheet, _ := cfg[sheetName].(map[string]interface{})
			startRow := 2 // 数据从第二行开始

			for i, rowData := range data {
				if err := saveCallback(tableName, rowData); err != nil {
					hasSaveErrors = true
					errorMsg := fmt.Sprintf("保存数据失败: %s", err.Error())
					if markErr := markErrorInExcel(xlFile, sheet["sheet"].(string), startRow+i, []string{errorMsg}); markErr != nil {
						return nil, nil, fmt.Errorf("标记错误信息失败: %w", markErr)
					}
					continue // 继续处理下一行数据
				}
				sheetData[sheetName] = append(sheetData[sheetName], rowData)
			}
		} else {
			sheetData[sheetName] = data
		}
	}

	// 检查是否有错误标记（包括解析错误和保存错误）
	hasRowErrors := hasSaveErrors

	// 如果有任何错误，返回带有错误标记的Excel文件
	if hasRowErrors {
		buffer, err := xlFile.WriteToBuffer()
		if err != nil {
			return sheetData, nil, fmt.Errorf("保存错误Excel失败: %w", err)
		}
		return sheetData, buffer.Bytes(), nil
	}

	// 如果没有错误，返回nil作为文件内容
	return sheetData, nil, nil
}

// hasField 检查结构体是否包含指定字段
func HasField(obj interface{}, fieldName string) bool {
	t := reflect.TypeOf(obj)
	_, found := t.FieldByName(fieldName)
	return found
}

// getSheetConfigs 获取工作表配置
func getSheetConfigs(cfg map[string]interface{}) map[string]map[string]interface{} {
	sheetConfigs := make(map[string]map[string]interface{})

	for key, value := range cfg {
		if configMap, ok := value.(map[string]interface{}); ok {
			sheetConfigs[strings.ToLower(key)] = configMap
		}
	}

	return sheetConfigs
}

// parseSheet 解析单个工作表的数据
func parseSheet(xlFile *excelize.File, cfg map[string]interface{}, noRequiredFields ...string) ([]map[string]interface{}, error) {
	sheet, ok := cfg["sheet"].(string)
	if !ok {
		return nil, fmt.Errorf("工作表名称配置无效")
	}

	rows, err := xlFile.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("读取工作表失败: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("工作表行数不足")
	}

	fields, ok := cfg["fields"].(map[string]map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("字段配置无效")
	}

	required, ok := cfg["required"].([]string)
	if !ok {
		required = []string{} // 如果没有必填字段，使用空切片
	}

	// 构建表头映射并验证必填字段
	headerMap := buildHeaderMap(rows[0], fields)
	if err := checkRequiredFields(headerMap, required, noRequiredFields...); err != nil {
		return nil, err
	}

	var parsedData []map[string]interface{}
	for rowIdx, row := range rows[1:] {
		if data := parseRow(row, headerMap, cfg, xlFile, rowIdx+2, noRequiredFields...); data != nil {
			parsedData = append(parsedData, data)
		}
	}

	return parsedData, nil
}

// parseRow 解析单行数据
func parseRow(row []string, headerMap map[string]int, cfg map[string]interface{}, xlFile *excelize.File, rowNum int, noRequiredFields ...string) map[string]interface{} {
	rowData := make(map[string]interface{})
	var errors []string
	isEmpty := true

	fields, ok := cfg["fields"].(map[string]map[string]interface{})
	if !ok {
		return nil
	}

	// 解析每个字段
	for fieldName, fieldConfig := range fields {
		if colIdx, exists := headerMap[fieldName]; exists {
			if value, err := parseFieldValue(row, colIdx, fieldConfig["type"].(string)); err != nil {
				fieldName := fieldConfig["name"].(string)
				errors = append(errors, fmt.Sprintf("%s: %s", fieldName, err.Error()))
			} else if value != nil {
				isEmpty = false
				rowData[fieldName] = value
			}
		}
	}

	// 如果行为空或存在错误,返回nil
	if isEmpty {
		return nil
	}

	// 标记错误并验证必填字段
	if len(errors) > 0 {
		sheet, _ := cfg["sheet"].(string)
		markErrorInExcel(xlFile, sheet, rowNum, errors)
		return nil
	}

	required, _ := cfg["required"].([]string)
	if !isValidRowData(rowData, required, noRequiredFields...) {
		return nil
	}

	return rowData
}

// buildHeaderMap 构建表头字段映射
func buildHeaderMap(headers []string, fields map[string]map[string]interface{}) map[string]int {
	headerMap := make(map[string]int)
	for colIdx, header := range headers {
		for fieldName, fieldConfig := range fields {
			if name, ok := fieldConfig["name"].(string); ok && name == header {
				headerMap[fieldName] = colIdx
			}
		}
	}
	return headerMap
}

// checkRequiredFields 检查必填字段是否存在
func checkRequiredFields(headerMap map[string]int, requiredFields []string, noRequiredFields ...string) error {
	for _, field := range requiredFields {
		if isContainField(field, noRequiredFields) {
			continue
		}
		if _, exists := headerMap[field]; !exists {
			return errors.New(fmt.Sprintf("必填字段 %s 不存在", field))
		}
	}
	return nil
}

// parseFieldValue 解析字段值
func parseFieldValue(row []string, colIdx int, fieldType string) (interface{}, error) {
	if colIdx >= len(row) || row[colIdx] == "" {
		return nil, nil
	}

	value := row[colIdx]
	if fieldType == "int" {
		if val, err := strconv.Atoi(value); err != nil {
			return nil, fmt.Errorf("无法转换为数字")
		} else {
			return val, nil
		}
	}
	return value, nil
}

func isContainField(fieldName string, requiredFields []string) bool {
	for _, field := range requiredFields {
		if field == fieldName {
			return true
		}
	}
	return false
}

// isValidRowData 验证行数据是否有效
func isValidRowData(rowData map[string]interface{}, requiredFields []string, noRequiredFields ...string) bool {
	for _, field := range requiredFields {
		if isContainField(field, noRequiredFields) {
			continue
		}
		if value, exists := rowData[field]; !exists || value == nil || value == "" {
			return false
		}
	}
	return true
}

// markErrorInExcel 在Excel中标记错误
func markErrorInExcel(xlFile *excelize.File, sheetName string, rowNum int, errors []string) error {
	// 获取最后一列作为错误标记列
	cols, err := xlFile.GetRows(sheetName)
	if err != nil {
		return fmt.Errorf("获取工作表失败: %w", err)
	}

	lastColName := string(rune('A' + len(cols[0])))
	cellName := fmt.Sprintf("%s%d", lastColName, rowNum)

	// 写入错误信息并设置红色字体
	if err := xlFile.SetCellValue(sheetName, cellName, strings.Join(errors, "; ")); err != nil {
		return fmt.Errorf("写入错误信息失败: %w", err)
	}

	style, err := xlFile.NewStyle(&excelize.Style{Font: &excelize.Font{Color: "FF0000"}})
	if err != nil || xlFile.SetCellStyle(sheetName, cellName, cellName, style) != nil {
		return fmt.Errorf("设置错误样式失败")
	}

	return nil
}

// SetExcelDownloadHeaders 设置Excel文件下载的响应头
func SetExcelDownloadHeaders(c *gin.Context, errorExcel []byte) {
	//SaveExcelToServer(errorExcel, "D:/test", "错误记录标记.xlsx")
	//c.Header("Content-Description", "File Transfer")
	//c.Header("Content-Disposition", "attachment; filename=错误记录标记.xlsx")
	//c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	//c.Header("Content-Transfer-Encoding", "binary")
	//c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", errorExcel)

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=error.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")
	// 发送文件内容
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", errorExcel)
}

// SaveExcelToServer 将Excel文件保存到服务器指定路径
// savePath: 保存路径，例如 "/data/excel/error_records/"
// fileName: 文件名，例如 "error_records_20240315.xlsx"
// 返回保存后的完整文件路径和可能的错误
func SaveExcelToServer(errorExcel []byte, savePath string, fileName string) (string, error) {
	// 确保保存路径存在
	if err := os.MkdirAll(savePath, 0755); err != nil {
		return "", fmt.Errorf("创建保存目录失败: %w", err)
	}

	// 构建完整的文件路径
	fullPath := filepath.Join(savePath, fileName)

	// 写入文件
	if err := os.WriteFile(fullPath, errorExcel, 0644); err != nil {
		return "", fmt.Errorf("保存Excel文件失败: %w", err)
	}

	return fullPath, nil
}
