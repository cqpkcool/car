package service

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"mbs/internal/module/car/vehicletype/config"
	"mbs/internal/module/car/vehicletype/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
)

// IVehicletypeService 车型任务配置服务接口
type IVehicletypeService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.Vehicletype, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.Vehicletype, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
	// 添加下拉数据获取方法
	GetTypeCodeOptions(ctx context.Context) ([]model.Options, error)
	GetCarCodeOptions(ctx context.Context) ([]model.Options, error)
	GetOptionCodeOptions(ctx context.Context) ([]model.Options, error)
	GetEcutypeOptions(ctx context.Context) ([]model.Options, error)
	GetEcunameOptions(ctx context.Context) ([]model.Options, error)
	GetDeviceTypeOptions(ctx context.Context) ([]model.Options, error)
}

// VehicletypeService 车型任务配置服务实现
type VehicletypeService struct {
	db *gorm.DB
}

// NewVehicletypeService 创建车型任务配置服务
func NewVehicletypeService(db *gorm.DB) IVehicletypeService {
	return &VehicletypeService{db: db}
}

// Add 创建车型任务
func (s *VehicletypeService) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.Vehicletype{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.Vehicletype{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.Vehicletype{}).Create(dbColMap)
	return result.Error
}

// Update 更新车型任务
func (s *VehicletypeService) Update(ctx context.Context, paramMap map[string]interface{}) error {

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.Vehicletype{})
	if err != nil {
		return err
	}

	condition, values, err := convert.ExtractPrimaryKey(dbColMap, "TYPE_CODE", "CAR_CODE", "OPTION_CODE", "ECUType", "ECUName", "DeviceType")
	if err != nil {
		return err
	}

	delete(dbColMap, "TYPE_CODE")
	delete(dbColMap, "CAR_CODE")
	delete(dbColMap, "OPTION_CODE")
	delete(dbColMap, "ECUType")
	delete(dbColMap, "ECUName")
	delete(dbColMap, "DeviceType")
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.Vehicletype{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除车型任务
func (s *VehicletypeService) Delete(ctx context.Context, keys map[string]interface{}) error {
	if keys == nil || len(keys) == 0 {
		return errors.New("主键不能为空")
	}
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if id, exists := keys["id"]; exists && id != "" && id != nil {
		query = query.Where("id = ?", id)
	}
	if typeCode, exists := keys["typeCode"]; exists && typeCode != "" && typeCode != nil {
		query = query.Where("TYPE_CODE = ?", typeCode)
	}
	if carCode, exists := keys["carCode"]; exists && carCode != "" && carCode != nil {
		query = query.Where("CAR_CODE = ?", carCode)
	}
	if optionCode, exists := keys["optionCode"]; exists && optionCode != "" && optionCode != nil {
		query = query.Where("OPTION_CODE = ?", optionCode)
	}
	if ecutype, exists := keys["ecutype"]; exists && ecutype != "" && ecutype != nil {
		query = query.Where("ECUType = ?", ecutype)
	}
	if ecuname, exists := keys["ecuname"]; exists && ecuname != "" && ecuname != nil {
		query = query.Where("ECUName = ?", ecuname)
	}
	if deviceType, exists := keys["deviceType"]; exists && deviceType != "" && deviceType != nil {
		query = query.Where("DeviceType = ?", deviceType)
	}
	result := query.Delete(&model.Vehicletype{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取车型任务
func (s *VehicletypeService) Get(ctx context.Context, keys map[string]interface{}) (*model.Vehicletype, error) {
	var param model.Vehicletype

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if id, exists := keys["id"]; exists && id != "" && id != nil {
		query = query.Where("id = ?", id)
	}
	if typeCode, exists := keys["typeCode"]; exists && typeCode != "" && typeCode != nil {
		query = query.Where("TYPE_CODE = ?", typeCode)
	}
	if carCode, exists := keys["carCode"]; exists && carCode != "" && carCode != nil {
		query = query.Where("CAR_CODE = ?", carCode)
	}
	if optionCode, exists := keys["optionCode"]; exists && optionCode != "" && optionCode != nil {
		query = query.Where("OPTION_CODE = ?", optionCode)
	}
	if ecutype, exists := keys["ecutype"]; exists && ecutype != "" && ecutype != nil {
		query = query.Where("ECUType = ?", ecutype)
	}
	if ecuname, exists := keys["ecuname"]; exists && ecuname != "" && ecuname != nil {
		query = query.Where("ECUName = ?", ecuname)
	}
	if deviceType, exists := keys["deviceType"]; exists && deviceType != "" && deviceType != nil {
		query = query.Where("DeviceType = ?", deviceType)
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

// List 查询车型任务列表
func (s *VehicletypeService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.Vehicletype, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定Vehicletype模型
	db := s.db.WithContext(ctx).Model(&model.Vehicletype{})
	// 定义查询条件
	conditions := config.GetVehicletypeQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.Vehicletype{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "_MASK_FROM_V2 DESC")
	var data []*model.Vehicletype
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
func (s *VehicletypeService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *VehicletypeService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.Vehicletype, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入车型任务
func (s *VehicletypeService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *VehicletypeService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.Vehicletype{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.Vehicletype{}).Create(data)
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

// GetTypeCodeOptions 获取车型系列下拉选项
func (s *VehicletypeService) GetTypeCodeOptions(ctx context.Context) ([]model.Options, error) {
	var results []model.Options

	err := s.db.WithContext(ctx).
		Model(&model.Vehicletype{}).
		Select("DISTINCT TYPE_CODE as value, TYPE_CODE as label").
		Where("TYPE_CODE != ''").
		Order("TYPE_CODE").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetCarCodeOptions 获取车型型号下拉选项
func (s *VehicletypeService) GetCarCodeOptions(ctx context.Context) ([]model.Options, error) {
	var results []model.Options

	query := s.db.WithContext(ctx).
		Model(&model.Vehicletype{}).
		Select("DISTINCT CAR_CODE as value, CAR_CODE as label").
		Where("CAR_CODE != ''")
	err := query.Order("CAR_CODE").Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetOptionCodeOptions 获取车型状态下拉选项
func (s *VehicletypeService) GetOptionCodeOptions(ctx context.Context) ([]model.Options, error) {
	var results []model.Options

	query := s.db.WithContext(ctx).
		Model(&model.Vehicletype{}).
		Select("DISTINCT OPTION_CODE as value, OPTION_CODE as label").
		Where("OPTION_CODE != ''")

	err := query.Order("OPTION_CODE").Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetEcutypeOptions 获取控制器类型下拉选项
func (s *VehicletypeService) GetEcutypeOptions(ctx context.Context) ([]model.Options, error) {
	var results []model.Options

	query := s.db.WithContext(ctx).
		Model(&model.Vehicletype{}).
		Select("DISTINCT ECUType as value, ECUType as label").
		Where("ECUType != ''")

	err := query.Order("ECUType").Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetEcunameOptions 获取控制器名称下拉选项
func (s *VehicletypeService) GetEcunameOptions(ctx context.Context) ([]model.Options, error) {
	var results []model.Options

	query := s.db.WithContext(ctx).
		Model(&model.Vehicletype{}).
		Select("DISTINCT ECUName as value, ECUName as label").
		Where("ECUName != ''")

	err := query.Order("ECUName").Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetDeviceTypeOptions 获取设备类型下拉选项
func (s *VehicletypeService) GetDeviceTypeOptions(ctx context.Context) ([]model.Options, error) {
	var results []model.Options

	query := s.db.WithContext(ctx).
		Model(&model.Vehicletype{}).
		Select("DISTINCT DeviceType as value, DeviceType as label").
		Where("DeviceType != ''")

	err := query.Order("DeviceType").Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}
