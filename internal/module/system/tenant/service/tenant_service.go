package service

import (
	"errors"
	model2 "mbs/internal/module/system/tenant/model"
	"time"

	"gorm.io/gorm"
)

type TenantService struct {
	db *gorm.DB
}

func NewTenantService(db *gorm.DB) *TenantService {
	return &TenantService{db: db}
}

// GetTenantList 获取租户列表
func (s *TenantService) GetTenantList(query model2.TenantQuery) ([]model2.Tenant, int64, error) {
	var tenants []model2.Tenant
	var total int64

	db := s.db.Model(&model2.Tenant{})

	// 添加查询条件
	if query.TenantName != "" {
		db = db.Where("tenant_name LIKE ?", "%"+query.TenantName+"%")
	}
	if query.Status != -1 {
		db = db.Where("status = ?", query.Status)
	}

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	err = db.Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&tenants).Error
	if err != nil {
		return nil, 0, err
	}

	return tenants, total, nil
}

// CreateTenant 创建租户
func (s *TenantService) CreateTenant(tenant *model2.Tenant) error {
	// 检查租户名是否已存在
	var count int64
	if err := s.db.Model(&model2.Tenant{}).Where("tenant_name = ?", tenant.TenantName).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("租户名已存在")
	}

	tenant.CreateTime = time.Now()
	return s.db.Create(tenant).Error
}

// UpdateTenant 更新租户
func (s *TenantService) UpdateTenant(tenant *model2.Tenant) error {
	// 检查租户是否存在
	var existingTenant model2.Tenant
	if err := s.db.First(&existingTenant, tenant.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("租户不存在")
		}
		return err
	}

	// 检查新的租户名是否与其他租户重复
	var count int64
	if err := s.db.Model(&model2.Tenant{}).Where("tenant_name = ? AND id != ?", tenant.TenantName, tenant.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("租户名已存在")
	}

	// 更新租户信息
	tenant.UpdateTime = time.Now()
	return s.db.Model(tenant).Updates(map[string]interface{}{
		"tenant_name": tenant.TenantName,
		"status":      tenant.Status,
		"update_time": tenant.UpdateTime,
	}).Error
}

// GetTenantByID 根据ID获取租户
func (s *TenantService) GetTenantByID(id int64) (*model2.Tenant, error) {
	var tenant model2.Tenant
	if err := s.db.First(&tenant, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("租户不存在")
		}
		return nil, err
	}
	return &tenant, nil
}

// EnableTenant 启用租户
func (s *TenantService) EnableTenant(id int64) error {
	result := s.db.Model(&model2.Tenant{}).Where("id = ?", id).Update("status", 1)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("租户不存在")
	}
	return nil
}

// DisableTenant 禁用租户
func (s *TenantService) DisableTenant(id int64) error {
	result := s.db.Model(&model2.Tenant{}).Where("id = ?", id).Update("status", 0)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("租户不存在")
	}
	return nil
}

// DeleteTenant 删除租户
func (s *TenantService) DeleteTenant(id int64) error {
	result := s.db.Delete(&model2.Tenant{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("租户不存在")
	}
	return nil
}
