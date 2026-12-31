package service

import (
	menuModel "mbs/internal/module/system/menu/model"
	model2 "mbs/internal/module/system/role/model"
	"time"

	"errors"

	"gorm.io/gorm"
)

type RoleService struct {
	db *gorm.DB
}

func NewRoleService(db *gorm.DB) *RoleService {
	return &RoleService{
		db: db,
	}
}

// GetRoleCount 获取角色总数
func (s *RoleService) GetRoleCount() (int64, error) {
	var count int64
	err := s.db.Model(&model2.Role{}).Count(&count).Error
	return count, err
}

// GetRoleList 获取角色列表
func (s *RoleService) GetRoleList(query *model2.RoleQuery) ([]model2.Role, int64, error) {
	var roles []model2.Role
	var total int64

	// 构建查询条件
	db := s.db.Model(&model2.Role{})

	// 添加查询条件
	if query.RoleName != "" {
		db = db.Where("role_name LIKE ?", "%"+query.RoleName+"%")
	}
	if query.RoleCode != "" {
		db = db.Where("role_code LIKE ?", "%"+query.RoleCode+"%")
	}
	if query.Status != nil {
		db = db.Where("status = ?", *query.Status)
	}

	// 获取总数
	err := db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (query.GetPage() - 1) * query.GetPageSize()
	err = db.Offset(offset).Limit(query.GetPageSize()).Find(&roles).Error
	if err != nil {
		return nil, 0, err
	}

	return roles, total, nil
}

// CreateRole 创建角色
func (s *RoleService) CreateRole(role *model2.Role) error {
	role.CreateTime = time.Now()
	return s.db.Create(role).Error
}

// UpdateRole 更新角色
func (s *RoleService) UpdateRole(role *model2.Role) error {
	role.UpdateTime = time.Now()
	return s.db.Model(role).Updates(map[string]interface{}{
		"role_name":   role.RoleName,
		"role_code":   role.RoleCode,
		"status":      role.Status,
		"update_time": role.UpdateTime,
	}).Error
}

// DeleteRole 删除角色
func (s *RoleService) DeleteRole(id int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 直接物理删除角色记录
		result := tx.Where("id = ?", id).Delete(&model2.Role{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("角色不存在")
		}

		// 清理无效的角色关联数据
		if err := tx.Exec("DELETE FROM sys_role_menu WHERE role_id NOT IN (SELECT id FROM sys_roles)").Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_user_role WHERE role_id NOT IN (SELECT id FROM sys_roles)").Error; err != nil {
			return err
		}
		return nil
	})
}

// GetRoleByID 根据ID获取角色
func (s *RoleService) GetRoleByID(id int64) (*model2.Role, error) {
	var role model2.Role
	err := s.db.Where("id = ? ", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// GetRoleMenuTreeData 获取角色菜单树数据
func (s *RoleService) GetRoleMenuTreeData(roleID int64) (interface{}, error) {
	var menus []*menuModel.Menu
	var roleMenus []int64

	// 先查询角色拥有的菜单ID
	err := s.db.Table("sys_role_menu").
		Where("role_id = ?", roleID).
		Pluck("menu_id", &roleMenus).Error
	if err != nil {
		return nil, err
	}

	// 查询所有启用的菜单
	err = s.db.Table("sys_menu").
		Where("status = ?", 1).
		Order("sort").
		Find(&menus).Error
	if err != nil {
		return nil, err
	}

	// 设置菜单的选中状态
	for _, menu := range menus {
		for _, roleMenuID := range roleMenus {
			if menu.ID == roleMenuID {
				menu.Checked = true
				break
			}
		}
	}

	// 构建树形结构
	return buildMenuTree(menus, 0), nil
}

// buildMenuTree 构建菜单树
func buildMenuTree(menus []*menuModel.Menu, parentID int64) []*menuModel.Menu {
	var tree []*menuModel.Menu
	for _, menu := range menus {
		if menu.ParentID == parentID {
			menu.Children = buildMenuTree(menus, menu.ID)
			tree = append(tree, menu)
		}
	}
	return tree
}

// AssignRoleMenus 保存角色菜单分配
func (s *RoleService) AssignRoleMenus(roleID int64, menuIDs []int64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 验证角色是否存在
		var count int64
		if err := tx.Model(&model2.Role{}).Where("id = ?", roleID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return errors.New("角色不存在")
		}

		// 删除原有的角色菜单关联
		if err := tx.Table("sys_role_menu").Where("role_id = ?", roleID).Delete(nil).Error; err != nil {
			return err
		}

		// 批量插入新的角色菜单关联
		if len(menuIDs) > 0 {
			roleMenus := make([]map[string]interface{}, len(menuIDs))
			for i, menuID := range menuIDs {
				roleMenus[i] = map[string]interface{}{
					"role_id": roleID,
					"menu_id": menuID,
				}
			}
			return tx.Table("sys_role_menu").Create(roleMenus).Error
		}
		return nil
	})
}
