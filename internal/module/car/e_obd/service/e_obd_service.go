package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/car/e_obd/config"
	"mbs/internal/module/car/e_obd/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// IEObdService OBD信息配置服务接口
type IEObdService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.EObd, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.EObd, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
	GetDistinctFieldValues(ctx context.Context, field string) ([]string, error)
}

// EObdService OBD信息配置服务实现
type EObdService struct {
	db *gorm.DB
}

// NewEObdService 创建OBD信息配置服务
func NewEObdService(db *gorm.DB) IEObdService {
	return &EObdService{db: db}
}

// Add 创建OBD信息
func (s *EObdService) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.EObd{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.EObd{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.EObd{}).Create(dbColMap)
	return result.Error
}

// Update 更新OBD信息
func (s *EObdService) Update(ctx context.Context, paramMap map[string]interface{}) error {

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.EObd{})
	if err != nil {
		return err
	}

	condition, values, err := convert.ExtractPrimaryKey(dbColMap, "ID", "VIN_CODE")
	if err != nil {
		return err
	}

	delete(dbColMap, "ID")
	delete(dbColMap, "VIN_CODE")
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.EObd{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除OBD信息
func (s *EObdService) Delete(ctx context.Context, keys map[string]interface{}) error {
	if keys == nil || len(keys) == 0 {
		return errors.New("主键不能为空")
	}
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if id, exists := keys["id"]; exists && id != "" && id != nil {
		query = query.Where("ID = ?", id)
	}
	if vinCode, exists := keys["vinCode"]; exists && vinCode != "" && vinCode != nil {
		query = query.Where("VIN_CODE = ?", vinCode)
	}
	result := query.Delete(&model.EObd{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取OBD信息
func (s *EObdService) Get(ctx context.Context, keys map[string]interface{}) (*model.EObd, error) {
	var param model.EObd

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if id, exists := keys["id"]; exists && id != "" && id != nil {
		query = query.Where("ID = ?", id)
	}
	if vinCode, exists := keys["vinCode"]; exists && vinCode != "" && vinCode != nil {
		query = query.Where("VIN_CODE = ?", vinCode)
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

// List 查询OBD信息列表
func (s *EObdService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.EObd, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定EObd模型
	db := s.db.WithContext(ctx).Model(&model.EObd{})
	// 定义查询条件
	conditions := config.GetEObdQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.EObd{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "ID,VIN_CODE DESC")
	var data []*model.EObd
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
func (s *EObdService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *EObdService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.EObd, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入OBD信息
func (s *EObdService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *EObdService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.EObd{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.EObd{}).Create(data)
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

// GetDistinctFieldValues 获取指定字段的不重复值
func (s *EObdService) GetDistinctFieldValues(ctx context.Context, field string) ([]string, error) {
	var values []string

	// 构建查询，获取指定字段的不重复值
	query := fmt.Sprintf("SELECT DISTINCT %s FROM e_obd WHERE %s IS NOT NULL AND %s != '' ORDER BY %s", field, field, field, field)

	err := s.db.WithContext(ctx).Raw(query).Pluck(field, &values).Error
	if err != nil {
		return nil, err
	}

	return values, nil
}
