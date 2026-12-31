package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/system/sys_param/config"
	"mbs/internal/module/system/sys_param/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// ISysParamService 系统参数配置配置服务接口
type ISysParamService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.SysParam, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.SysParam, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
}

// SysParamService 系统参数配置配置服务实现
type SysParamService struct {
	db *gorm.DB
}

// NewSysParamService 创建系统参数配置配置服务
func NewSysParamService(db *gorm.DB) ISysParamService {
	return &SysParamService{db: db}
}

// Add 创建系统参数配置
func (s *SysParamService) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.SysParam{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap,&model.SysParam{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.SysParam{}).Create(dbColMap)
	return result.Error
}

// Update 更新系统参数配置
func (s *SysParamService) Update(ctx context.Context, paramMap map[string]interface{}) error {
	
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.SysParam{})
	if err != nil {
		return err
	}
	
	condition, values, err := convert.ExtractPrimaryKey(dbColMap, "param_key")
	if err != nil {
		return err
	}
	
	delete(dbColMap, "param_key")
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.SysParam{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除系统参数配置
func (s *SysParamService) Delete(ctx context.Context, keys map[string]interface{}) error {
	if keys == nil || len(keys) == 0 {
		return errors.New("主键不能为空")
	}
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if keys["paramKey"] != "" {
		query = query.Where("param_key = ?", keys["paramKey"])
	}
	result := query.Delete(&model.SysParam{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取系统参数配置
func (s *SysParamService) Get(ctx context.Context, keys map[string]interface{}) (*model.SysParam, error) {
	var param model.SysParam

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if keys["paramKey"] != "" {
		query = query.Where("param_key = ?", keys["paramKey"])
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

// List 查询系统参数配置列表
func (s *SysParamService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.SysParam, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定SysParam模型
	db := s.db.WithContext(ctx).Model(&model.SysParam{})
	// 定义查询条件
	conditions := config.GetSysParamQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.SysParam{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "param_key DESC")
	var data []*model.SysParam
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
func (s *SysParamService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *SysParamService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.SysParam, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入系统参数配置
func (s *SysParamService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *SysParamService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.SysParam{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.SysParam{}).Create(data)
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


