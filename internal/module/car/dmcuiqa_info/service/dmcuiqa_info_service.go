package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/car/dmcuiqa_info/config"
	"mbs/internal/module/car/dmcuiqa_info/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// IDmcuiqaInfoService 电机码IQA码配置服务接口
type IDmcuiqaInfoService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.DmcuiqaInfo, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.DmcuiqaInfo, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
	GetFieldValues(ctx context.Context, field string) ([]string, error)
}

// DmcuiqaInfoService 电机码IQA码配置服务实现
type DmcuiqaInfoService struct {
	db *gorm.DB
}

// NewDmcuiqaInfoService 创建电机码IQA码配置服务
func NewDmcuiqaInfoService(db *gorm.DB) IDmcuiqaInfoService {
	return &DmcuiqaInfoService{db: db}
}

// Add 创建电机码IQA码
func (s *DmcuiqaInfoService) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.DmcuiqaInfo{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.DmcuiqaInfo{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.DmcuiqaInfo{}).Create(dbColMap)
	return result.Error
}

// Update 更新电机码IQA码
func (s *DmcuiqaInfoService) Update(ctx context.Context, paramMap map[string]interface{}) error {

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.DmcuiqaInfo{})
	if err != nil {
		return err
	}

	condition, values, err := convert.ExtractPrimaryKey(dbColMap, "CAR_CODE")
	if err != nil {
		return err
	}

	delete(dbColMap, "CAR_CODE")
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.DmcuiqaInfo{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除电机码IQA码
func (s *DmcuiqaInfoService) Delete(ctx context.Context, keys map[string]interface{}) error {
	if keys == nil || len(keys) == 0 {
		return errors.New("主键不能为空")
	}
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if carCode, exists := keys["carCode"]; exists && carCode != "" && carCode != nil {
		query = query.Where("CAR_CODE = ?", carCode)
	}
	if datetime, exists := keys["datetime"]; exists && datetime != "" && datetime != nil {
		query = query.Where("Datetime = ?", datetime)
	}
	result := query.Delete(&model.DmcuiqaInfo{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取电机码IQA码
func (s *DmcuiqaInfoService) Get(ctx context.Context, keys map[string]interface{}) (*model.DmcuiqaInfo, error) {
	var param model.DmcuiqaInfo

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if carCode, exists := keys["carCode"]; exists && carCode != "" && carCode != nil {
		query = query.Where("CAR_CODE = ?", carCode)
	}
	if datetime, exists := keys["datetime"]; exists && datetime != "" && datetime != nil {
		query = query.Where("Datetime = ?", datetime)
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

// List 查询电机码IQA码列表
func (s *DmcuiqaInfoService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.DmcuiqaInfo, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定DmcuiqaInfo模型
	db := s.db.WithContext(ctx).Model(&model.DmcuiqaInfo{})
	// 定义查询条件
	conditions := config.GetDmcuiqaInfoQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.DmcuiqaInfo{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "Datetime DESC")
	var data []*model.DmcuiqaInfo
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
func (s *DmcuiqaInfoService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *DmcuiqaInfoService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.DmcuiqaInfo, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入电机码IQA码
func (s *DmcuiqaInfoService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *DmcuiqaInfoService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.DmcuiqaInfo{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.DmcuiqaInfo{}).Create(data)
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
func (s *DmcuiqaInfoService) GetFieldValues(ctx context.Context, field string) ([]string, error) {
	var values []string

	// 定义字段映射，将前端字段名映射到数据库字段名
	fieldMap := map[string]string{
		"carCode0":   "CAR_CODE",
		"optionCode": "OPTION_CODE",
		"carCode":    "CarCode",
	}

	// 获取数据库字段名
	dbField, exists := fieldMap[field]
	if !exists {
		return nil, errors.New("不支持的字段: " + field)
	}

	// 查询不重复的值
	result := s.db.WithContext(ctx).
		Model(&model.DmcuiqaInfo{}).
		Distinct(dbField).
		Where(dbField+" != '' AND "+dbField+" IS NOT NULL").
		Order(dbField+" ASC").
		Pluck(dbField, &values)

	if result.Error != nil {
		return nil, result.Error
	}

	return values, nil
}
