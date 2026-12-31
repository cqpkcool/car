package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/car/result_config_info2/config"
	"mbs/internal/module/car/result_config_info2/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// IResultConfigInfo2Service 检测结果配置服务接口
type IResultConfigInfo2Service interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.ResultConfigInfo2, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.ResultConfigInfo2, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
	GetFieldValues(ctx context.Context, field string) ([]string, error)
}

// ResultConfigInfo2Service 检测结果配置服务实现
type ResultConfigInfo2Service struct {
	db *gorm.DB
}

// NewResultConfigInfo2Service 创建检测结果配置服务
func NewResultConfigInfo2Service(db *gorm.DB) IResultConfigInfo2Service {
	return &ResultConfigInfo2Service{db: db}
}

// Add 创建检测结果
func (s *ResultConfigInfo2Service) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.ResultConfigInfo2{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.ResultConfigInfo2{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.ResultConfigInfo2{}).Create(dbColMap)
	return result.Error
}

// Update 更新检测结果
func (s *ResultConfigInfo2Service) Update(ctx context.Context, paramMap map[string]interface{}) error {

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.ResultConfigInfo2{})
	if err != nil {
		return err
	}

	condition, values, err := convert.ExtractPrimaryKey(dbColMap, "ID", "VIN", "CREATION_DATE")
	if err != nil {
		return err
	}

	delete(dbColMap, "ID")
	delete(dbColMap, "VIN")
	delete(dbColMap, "CREATION_DATE")
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.ResultConfigInfo2{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除检测结果
func (s *ResultConfigInfo2Service) Delete(ctx context.Context, keys map[string]interface{}) error {
	if keys == nil || len(keys) == 0 {
		return errors.New("主键不能为空")
	}
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if id, exists := keys["id"]; exists && id != "" && id != nil {
		query = query.Where("ID = ?", id)
	}
	if vin, exists := keys["vin"]; exists && vin != "" && vin != nil {
		query = query.Where("VIN = ?", vin)
	}
	if creationDate, exists := keys["creationDate"]; exists && creationDate != "" && creationDate != nil {
		query = query.Where("CREATION_DATE = ?", creationDate)
	}
	result := query.Delete(&model.ResultConfigInfo2{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取检测结果
func (s *ResultConfigInfo2Service) Get(ctx context.Context, keys map[string]interface{}) (*model.ResultConfigInfo2, error) {
	var param model.ResultConfigInfo2

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if id, exists := keys["id"]; exists && id != "" && id != nil {
		query = query.Where("ID = ?", id)
	}
	if vin, exists := keys["vin"]; exists && vin != "" && vin != nil {
		query = query.Where("VIN = ?", vin)
	}
	if creationDate, exists := keys["creationDate"]; exists && creationDate != "" && creationDate != nil {
		query = query.Where("CREATION_DATE = ?", creationDate)
	}
	result := query.First(&param)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &param, nil
}

// List 查询检测结果列表
func (s *ResultConfigInfo2Service) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.ResultConfigInfo2, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定ResultConfigInfo2模型
	db := s.db.WithContext(ctx).Model(&model.ResultConfigInfo2{})
	// 定义查询条件
	conditions := config.GetResultConfigInfo2QueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.ResultConfigInfo2{})
	if err != nil {
		return nil, 0, err
	}
	// 构建查询条件
	whereStr, values, err := convert.BuildWhereConditions(searchCondition, *conditions)
	if err != nil {
		return nil, 0, err
	}

	// 应用查询条件
	if whereStr != "" {
		db = db.Where(whereStr, values...)
	}

	// 查询总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取排序条件
	orderBy := convert.BuildOrderBy(pageInfo, "ID DESC,VIN DESC,CREATION_DATE DESC")
	var data []*model.ResultConfigInfo2
	// 查询列表
	//var data []map[string]interface{}
	err = db.Order(orderBy).
		Offset(((*pageInfo)["page"].(int) - 1) * (*pageInfo)["pageSize"].(int)).
		Limit((*pageInfo)["pageSize"].(int)).
		Find(&data).Error
	if err != nil {
		return nil, 0, err
	}
	// 将data中的key转换为驼峰命名
	//data = convert.MapSliceKeysToCamelCase(data)
	return data, total, nil
}

// ExportToExcel 导出订单表到Excel
func (s *ResultConfigInfo2Service) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
	if searchCondition == nil {
		return nil, errors.New("搜索条件不能为空")
	}

	// 获取数据
	params, err := s.getExportData(ctx, searchCondition)
	if err != nil {
		return nil, fmt.Errorf("获取导出数据失败: %w", err)
	}

	// 创建并配置Excel文件
	f, sheetName, titles, err := config.CreateAndConfigureExcel()
	if err != nil {
		return nil, fmt.Errorf("创建Excel文件失败: %w", err)
	}

	// 填充数据
	if err := config.FillExcelData(f, sheetName, titles, params); err != nil {
		return nil, fmt.Errorf("填充Excel数据失败: %w", err)
	}

	// 导出为字节数组
	return excel.ExportToBytes(f)
}

// getExportData 获取导出数据
func (s *ResultConfigInfo2Service) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.ResultConfigInfo2, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入检测结果
func (s *ResultConfigInfo2Service) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
	// 检查文件数据是否为空
	if len(fileData) == 0 {
		return nil, errors.New("文件内容为空")
	}

	// 创建一个内存副本，以便可以多次读取
	fileDataCopy := make([]byte, len(fileData))
	copy(fileDataCopy, fileData)

	// 判断文件类型
	isXLSX := true
	// 检查文件头部标识，判断是否为xlsx格式（ZIP格式以PK\003\004开头）
	if len(fileData) < 4 || string(fileData[0:4]) != "PK\003\004" {
		isXLSX = false
	}

	var result []byte
	var err error

	if isXLSX {
		// 处理 .xlsx 格式文件
		result, err = s.importFromXLSX(ctx, fileDataCopy)
		if err != nil {
			return nil, errors.New("XLSX格式导入失败:" + err.Error())
		}
	} else {
		// 处理 .xls 格式文件
		return nil, errors.New("Excel导入失败")
	}
	return result, nil
}

// importFromXLSX 从.xlsx格式Excel导入订单表
func (s *ResultConfigInfo2Service) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.ResultConfigInfo2{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.ResultConfigInfo2{}).Create(data)
		return result.Error
	}
	var noRequiredFields []string
	if isTenantIdExist {
		noRequiredFields = []string{"tenant_id"}
	}
	// 解析Excel文件
	_, errorExcel, err := excel.ParseExcelFileTenantId(fileData, config.ConfigInfo, saveCallback, noRequiredFields...)
	// 创建导入统计实例
	return errorExcel, err
}

// GetFieldValues 获取指定字段的不重复值
func (s *ResultConfigInfo2Service) GetFieldValues(ctx context.Context, field string) ([]string, error) {
	var values []string

	// 定义字段映射，将前端字段名映射到数据库字段名
	fieldMap := map[string]string{
		"typeCode":   "TYPE_CODE",   // 车辆系列
		"carCode":    "CAR_CODE",    // 车辆型号
		"optionCode": "OPTION_CODE", // 车辆状态
	}

	// 获取数据库字段名
	dbField, exists := fieldMap[field]
	if !exists {
		return nil, errors.New("不支持的字段: " + field)
	}

	// 查询不重复的值
	result := s.db.WithContext(ctx).
		Model(&model.ResultConfigInfo2{}).
		Distinct(dbField).
		Where(dbField+" != '' AND "+dbField+" IS NOT NULL").
		Order(dbField+" ASC").
		Pluck(dbField, &values)

	if result.Error != nil {
		return nil, result.Error
	}

	return values, nil
}
