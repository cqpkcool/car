package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/mbs/mbs_program/config"
	"mbs/internal/module/mbs/mbs_program/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// IMbsProgramService 节目制作配置服务接口
type IMbsProgramService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) (*int, error)
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, keys map[string]interface{}) error
	Get(ctx context.Context, keys map[string]interface{}) (*model.MbsProgram, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.MbsProgram, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
}

// MbsProgramService 节目制作配置服务实现
type MbsProgramService struct {
	db *gorm.DB
}

// NewMbsProgramService 创建节目制作配置服务
func NewMbsProgramService(db *gorm.DB) IMbsProgramService {
	return &MbsProgramService{db: db}
}

// Add 创建节目制作
func (s *MbsProgramService) Add(ctx context.Context, paramMap map[string]interface{}) (*int, error) {
	// 检查并设置租户ID
	isTenantIdExist := excel.HasField(model.MbsProgram{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist && tenantId != nil {
		paramMap["tenantId"] = tenantId
	}

	// 检查并设置用户ID
	isUserIdExist := excel.HasField(model.MbsProgram{}, "UserId")
	userId := ctx.Value("user_id")
	if isUserIdExist && userId != nil {
		paramMap["userId"] = userId
	}

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.MbsProgram{})
	if err != nil {
		return nil, err
	}

	// 创建一个MbsProgram实例用于获取ID
	var newProgram model.MbsProgram
	result := s.db.WithContext(ctx).Model(&newProgram).Create(dbColMap)
	if result.Error != nil {
		return nil, result.Error
	}

	// 返回新创建记录的ID
	return newProgram.Id, nil
}

// Update 更新节目制作
func (s *MbsProgramService) Update(ctx context.Context, paramMap map[string]interface{}) error {

	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.MbsProgram{})
	if err != nil {
		return err
	}

	condition, values, err := convert.ExtractPrimaryKey(dbColMap)
	if err != nil {
		return err
	}

	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.MbsProgram{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除节目制作
func (s *MbsProgramService) Delete(ctx context.Context, keys map[string]interface{}) error {
	if keys == nil || len(keys) == 0 {
		return errors.New("主键不能为空")
	}
	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if keys["id"] != "" {
		query = query.Where("id = ?", keys["id"])
	}
	result := query.Delete(&model.MbsProgram{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Get 获取节目制作
func (s *MbsProgramService) Get(ctx context.Context, keys map[string]interface{}) (*model.MbsProgram, error) {
	var param model.MbsProgram

	// 构建联合主键条件
	query := s.db.WithContext(ctx)

	if keys["id"] != "" {
		query = query.Where("id = ?", keys["id"])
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

// List 查询节目制作列表
func (s *MbsProgramService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.MbsProgram, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定MbsProgram模型
	db := s.db.WithContext(ctx).Model(&model.MbsProgram{})
	// 定义查询条件
	conditions := config.GetMbsProgramQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.MbsProgram{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "id DESC")
	var data []*model.MbsProgram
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
func (s *MbsProgramService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *MbsProgramService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.MbsProgram, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入节目制作
func (s *MbsProgramService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *MbsProgramService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.MbsProgram{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.MbsProgram{}).Create(data)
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
