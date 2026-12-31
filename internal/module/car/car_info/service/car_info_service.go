package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/car/car_info/config"
	"mbs/internal/module/car/car_info/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// ICarInfoService 车架号配置服务接口
type ICarInfoService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.CarInfo, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.CarInfo, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)

	// 下拉框数据服务
	GetVehicleTypes(ctx context.Context) ([]string, error)
	GetVehicleModels(ctx context.Context, vehicleType string) ([]string, error)
	GetVehicleStatus(ctx context.Context, vehicleModel string) ([]string, error)
	GetAttributeCodes(ctx context.Context) ([]string, error)
}

// CarInfoService 车架号配置服务实现
type CarInfoService struct {
	db *gorm.DB
}

// NewCarInfoService 创建车架号配置服务
func NewCarInfoService(db *gorm.DB) ICarInfoService {
	return &CarInfoService{db: db}
}

// Add 创建车架号
func (s *CarInfoService) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.CarInfo{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.CarInfo{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.CarInfo{}).Create(dbColMap)
	return result.Error
}

// Update 更新车架号
func (s *CarInfoService) Update(ctx context.Context, paramMap map[string]interface{}) error {

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.CarInfo{})
	if err != nil {
		return err
	}

	condition, values, err := convert.ExtractPrimaryKey(dbColMap, "DJ_VIN")
	if err != nil {
		return err
	}

	delete(dbColMap, "DJ_VIN")
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.CarInfo{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除车架号
func (s *CarInfoService) Delete(ctx context.Context, keys map[string]interface{}) error {
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if keys["djVin"] != "" {
		query = query.Where("DJ_VIN = ?", keys["djVin"])
	}
	result := query.Delete(&model.CarInfo{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取车架号
func (s *CarInfoService) Get(ctx context.Context, keys map[string]interface{}) (*model.CarInfo, error) {
	var param model.CarInfo

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if keys["djVin"] != "" {
		query = query.Where("DJ_VIN = ?", keys["djVin"])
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

// List 查询车架号列表
func (s *CarInfoService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.CarInfo, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定CarInfo模型
	db := s.db.WithContext(ctx).Model(&model.CarInfo{})
	// 定义查询条件
	conditions := config.GetCarInfoQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.CarInfo{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "DJ_DATETIME DESC")
	var data []*model.CarInfo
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
func (s *CarInfoService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *CarInfoService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.CarInfo, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入车架号
func (s *CarInfoService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *CarInfoService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.CarInfo{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.CarInfo{}).Create(data)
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

// GetVehicleTypes 获取车型信息列表
func (s *CarInfoService) GetVehicleTypes(ctx context.Context) ([]string, error) {
	var types []string
	err := s.db.WithContext(ctx).Table("car_info").
		Select("DISTINCT DJ_CXXL").
		Where("DJ_CXXL IS NOT NULL AND DJ_CXXL != ''").
		Pluck("DJ_CXXL", &types).
		Error
	return types, err
}

// GetVehicleModels 获取车型型号列表
func (s *CarInfoService) GetVehicleModels(ctx context.Context, vehicleType string) ([]string, error) {
	var models []string
	err := s.db.WithContext(ctx).Table("car_info").
		Select("DISTINCT DJ_CLXH").
		Where("DJ_CLXH IS NOT NULL AND DJ_CLXH != ''").
		Where("DJ_CXXL LIKE ?", "%"+vehicleType+"%").
		Pluck("DJ_CLXH", &models).
		Error
	return models, err
}

// GetVehicleStatus 获取车型状态列表
func (s *CarInfoService) GetVehicleStatus(ctx context.Context, vehicleModel string) ([]string, error) {
	var status []string
	err := s.db.WithContext(ctx).Table("car_info").
		Select("DISTINCT DJ_CXZT").
		Where("DJ_CXZT IS NOT NULL AND DJ_CXZT != ''").
		Where("DJ_CLXH = ?", vehicleModel).
		Pluck("DJ_CXZT", &status).
		Error
	return status, err
}

// GetAttributeCodes 获取定制编码列表
func (s *CarInfoService) GetAttributeCodes(ctx context.Context) ([]string, error) {
	var codes []string
	err := s.db.WithContext(ctx).Table("car_info").
		Select("DISTINCT ATTRIBUTE_CODE").
		Where("ATTRIBUTE_CODE IS NOT NULL AND ATTRIBUTE_CODE != ''").
		Pluck("ATTRIBUTE_CODE", &codes).
		Error
	return codes, err
}
