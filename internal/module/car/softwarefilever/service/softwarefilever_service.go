package service

import (
	"context"
	"errors"
	"fmt"
	"mbs/internal/module/car/softwarefilever/config"
	"mbs/internal/module/car/softwarefilever/model"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"

	"gorm.io/gorm"
)

// ISoftwarefileverService 软件版本配置服务接口
type ISoftwarefileverService interface {
	Add(ctx context.Context, paramMap map[string]interface{}) error
	Update(ctx context.Context, paramMap map[string]interface{}) error
	Delete(ctx context.Context, id interface{}) error
	DeleteBatch(ctx context.Context, ids []string) error
	Get(ctx context.Context, id interface{}) (*model.Softwarefilever, error)
	List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.Softwarefilever, int64, error)
	ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error)
	ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error)
	GetFileContent(ctx context.Context, softwareName string) ([]byte, error)
}

// SoftwarefileverService 软件版本配置服务实现
type SoftwarefileverService struct {
	db *gorm.DB
}

// NewSoftwarefileverService 创建软件版本配置服务
func NewSoftwarefileverService(db *gorm.DB) ISoftwarefileverService {
	return &SoftwarefileverService{db: db}
}

// Add 创建软件版本
func (s *SoftwarefileverService) Add(ctx context.Context, paramMap map[string]interface{}) error {
	isTenantIdExist := excel.HasField(model.Softwarefilever{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	if isTenantIdExist {
		paramMap["tenantId"] = tenantId
	}
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.Softwarefilever{})
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.Softwarefilever{}).Create(dbColMap)
	return result.Error
}

// Update 更新软件版本
func (s *SoftwarefileverService) Update(ctx context.Context, paramMap map[string]interface{}) error {
	condition, values, err := convert.ExtractPrimaryKey(paramMap, "softwareName")
	if err != nil {
		return err
	}
	delete(paramMap, "softwareName")
	dbColMap, err := convert.ConvertMapTypeByOrmDbCol(paramMap, &model.Softwarefilever{})
	if err != nil {
		return err
	}
	//convert.MapCamelToSnake(paramMap)
	// 更新记录
	result := s.db.WithContext(ctx).Model(&model.Softwarefilever{}).Where(condition, values...).Updates(dbColMap)
	if result.Error != nil {
		return result.Error
	}
	// if result.RowsAffected == 0 {
	// 	return gorm.ErrRecordNotFound
	// }
	return nil
}

// Delete 删除软件版本
func (s *SoftwarefileverService) Delete(ctx context.Context, id interface{}) error {
	result := s.db.WithContext(ctx).Where("SoftwareName = ?", id).Delete(&model.Softwarefilever{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// DeleteBatch 批量删除软件版本
func (s *SoftwarefileverService) DeleteBatch(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errors.New("请选择要删除的项")
	}
	result := s.db.WithContext(ctx).Where("SoftwareName IN ?", ids).Delete(&model.Softwarefilever{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

// Get 获取软件版本
func (s *SoftwarefileverService) Get(ctx context.Context, id interface{}) (*model.Softwarefilever, error) {
	var param model.Softwarefilever
	result := s.db.WithContext(ctx).Where("SoftwareName = ?", id).Select("Name,SoftwareName,SoftwareFileName,Softwarever,Instructions,Datetime").First(&param)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &param, nil
}

// List 查询软件版本列表
func (s *SoftwarefileverService) List(ctx context.Context, searchCondition *map[string]interface{}, pageInfo *map[string]interface{}) ([]*model.Softwarefilever, int64, error) {
	// 创建一个数据库查询构建器,使用当前上下文并指定Softwarefilever模型
	db := s.db.WithContext(ctx).Model(&model.Softwarefilever{}).Select("Name,SoftwareName,SoftwareFileName,Softwarever,Instructions,Datetime")
	// 定义查询条件
	conditions := config.GetSoftwarefileverQueryConditions()
	_, err := convert.ConvertMapTypeByOrm(searchCondition, &model.Softwarefilever{})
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
	orderBy := convert.BuildOrderBy(pageInfo, "SoftwareName DESC")
	var data []*model.Softwarefilever
	// 查询列表
	//var data []map[string]interface{}
	err = db.Order(orderBy).
		Find(&data).Error
	if err != nil {
		return nil, 0, err
	}
	// 将data中的key转换为驼峰命名
	//data = convert.MapSliceKeysToCamelCase(data)
	return data, total, nil
}

// ExportToExcel 导出订单表到Excel
func (s *SoftwarefileverService) ExportToExcel(ctx context.Context, searchCondition *map[string]interface{}) ([]byte, error) {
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
func (s *SoftwarefileverService) getExportData(ctx context.Context, searchCondition *map[string]interface{}) ([]*model.Softwarefilever, error) {
	noPageQueryMap := convert.GetNoPageQueryMap(searchCondition)
	params, _, err := s.List(ctx, searchCondition, noPageQueryMap)
	if err != nil {
		return nil, err
	}
	return params, nil
}

// ImportFromExcel 从Excel导入软件版本
func (s *SoftwarefileverService) ImportFromExcel(ctx context.Context, fileData []byte) ([]byte, error) {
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
func (s *SoftwarefileverService) importFromXLSX(ctx context.Context, fileData []byte) ([]byte, error) {
	isTenantIdExist := excel.HasField(model.Softwarefilever{}, "TenantId")
	tenantId := ctx.Value("tenant_id")
	// 定义保存回调函数
	saveCallback := func(tableName string, data map[string]interface{}) error {
		// TODO: 实现数据保存逻辑
		if isTenantIdExist {
			data["tenant_id"] = tenantId
		}
		result := s.db.WithContext(ctx).Model(&model.Softwarefilever{}).Create(data)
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

// GetFileContent 获取软件文件内容
func (s *SoftwarefileverService) GetFileContent(ctx context.Context, softwareName string) ([]byte, error) {
	var softwarefilever model.Softwarefilever
	result := s.db.WithContext(ctx).Model(&model.Softwarefilever{}).
		Where("SoftwareName = ?", softwareName).
		Select("SoftwareFile").
		First(&softwarefilever)
	if result.Error != nil {
		return nil, result.Error
	}

	if len(softwarefilever.SoftwareFile) == 0 {
		return nil, errors.New("文件内容为空")
	}

	// 直接返回二进制数据，不再需要Base64解码
	return softwarefilever.SoftwareFile, nil
}
