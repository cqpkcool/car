package service

import (
	"errors"
	"mbs/internal/database"
	"mbs/internal/module/system/menu/model"
	"mbs/internal/utils/convert"
	"time"

	"gorm.io/gorm"
)

type MenuService struct {
	db *gorm.DB
}

func NewMenuService() *MenuService {
	return &MenuService{db: database.GetDB()}
}

// GetUserMenus 获取用户的菜单列表
func (s *MenuService) GetUserMenus(userId interface{}) ([]model.Menu, error) {
	var menus []model.Menu

	// 将 interface{} 类型的 userId 转换为 uint
	userIdUint := convert.ToInt64(userId)

	// 使用原生SQL查询用户角色关联的菜单
	query := `
        SELECT DISTINCT m.* 
        FROM sys_menu m 
        LEFT JOIN sys_role_menu rm ON m.id = rm.menu_id 
        LEFT JOIN sys_user_role ur ON rm.role_id = ur.role_id 
        WHERE ur.user_id = ? AND m.status = ? 
        ORDER BY m.sort,m.id
    `

	err := s.db.Raw(query, userIdUint, 1).Scan(&menus).Error
	if err != nil {
		return nil, errors.New("获取菜单列表失败")
	}

	// 将菜单列表转换为树形结构
	treeMenus := s.buildMenuTree(menus)
	return treeMenus, nil
}

func (s *MenuService) GetAllMenus() ([]model.Menu, error) {
	var menus []model.Menu
	// 使用原生SQL查询用户角色关联的菜单
	query := `
        SELECT DISTINCT m.* 
        FROM sys_menu m 
        LEFT JOIN sys_role_menu rm ON m.id = rm.menu_id 
        LEFT JOIN sys_user_role ur ON rm.role_id = ur.role_id 
        WHERE  m.status = ? 
        ORDER BY m.sort
    `

	err := s.db.Raw(query, 1).Scan(&menus).Error
	if err != nil {
		return nil, errors.New("获取菜单列表失败")
	}

	// 将菜单列表转换为树形结构
	treeMenus := s.buildMenuTree(menus)
	return treeMenus, nil
}

// buildMenuTree 构建菜单树形结构
// 参数说明：
//   - menus: 输入的菜单列表，包含所有菜单项
//
// 返回值说明：
//   - []model.Menu: 返回构建好的树形结构菜单列表
func (s *MenuService) buildMenuTree(menus []model.Menu) []model.Menu {
	// 初始化返回的树形菜单切片
	menuTree := make([]model.Menu, 0)
	// 创建一个map用于存储菜单ID和菜单指针的映射关系，方便快速查找
	menuMap := make(map[int64]*model.Menu)

	// 第一次遍历：构建菜单ID到菜单指针的映射关系
	// 这样可以在后续构建父子关系时快速找到对应的菜单节点
	for i := range menus {
		menuCopy := menus[i]
		menuMap[menuCopy.ID] = &menuCopy
		// 初始化每个菜单的子菜单切片
		menuMap[menuCopy.ID].Children = make([]*model.Menu, 0)
	}

	// 第二次遍历：构建树形结构
	for _, menu := range menus {
		if menu.ParentID != 0 {
			// 处理子节点：将当前菜单添加到其父菜单的children中
			if parent, exists := menuMap[menu.ParentID]; exists {
				if child, exists := menuMap[menu.ID]; exists {
					parent.Children = append(parent.Children, child)
				}
			}
		}
	}
	for _, menu := range menus {
		if menu.ParentID == 0 {
			// 处理根节点：ParentID为0的为顶级菜单
			if node, exists := menuMap[menu.ID]; exists {
				menuTree = append(menuTree, *node)
			}
		}
	}

	return menuTree
}

// GetMenuList 获取菜单列表
func (s *MenuService) GetMenuList(conditions map[string]interface{}) ([]model.Menu, error) {
	var menus []model.Menu

	query := s.db.Model(&model.Menu{}).Order("sort")

	// 添加搜索条件
	if name, ok := conditions["name"].(string); ok && name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if path, ok := conditions["path"].(string); ok && path != "" {
		query = query.Where("path LIKE ?", "%"+path+"%")
	}
	if component, ok := conditions["component"].(string); ok && component != "" {
		query = query.Where("component LIKE ?", "%"+component+"%")
	}
	if status, ok := conditions["status"].(string); ok && status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Find(&menus).Error
	if err != nil {
		return nil, errors.New("获取菜单列表失败")
	}

	return s.buildMenuTree(menus), nil
}

// GetMenuInfo 获取菜单详情
func (s *MenuService) GetMenuInfo(id string) (*model.Menu, error) {
	var menu model.Menu
	err := s.db.Where("id = ?", id).First(&menu).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("菜单不存在")
		}
		return nil, errors.New("获取菜单信息失败")
	}
	return &menu, nil
}

// CreateMenu 创建菜单
func (s *MenuService) CreateMenu(menu *model.Menu) error {
	// 检查同级菜单下是否存在相同名称的菜单
	var count int64
	s.db.Model(&model.Menu{}).Where("parent_id = ? AND name = ?", menu.ParentID, menu.Name).Count(&count)
	if count > 0 {
		return errors.New("同级菜单下已存在相同名称的菜单")
	}
	menu.RootId = menu.ParentID
	// 创建菜单
	err := s.db.Create(menu).Error
	if err != nil {
		return errors.New("创建菜单失败")
	}
	return nil
}

// UpdateMenu 更新菜单
func (s *MenuService) UpdateMenu(menu *model.Menu) error {
	// 检查菜单是否存在
	var existMenu model.Menu
	err := s.db.First(&existMenu, menu.ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("菜单不存在")
		}
		return errors.New("获取菜单信息失败")
	}

	// 检查同级菜单下是否存在相同名称的其他菜单
	var count int64
	s.db.Model(&model.Menu{}).Where("parent_id = ? AND name = ? AND id != ?", menu.ParentID, menu.Name, menu.ID).Count(&count)
	if count > 0 {
		return errors.New("同级菜单下已存在相同名称的菜单")
	}

	// 更新菜单
	err = s.db.Model(menu).Updates(map[string]interface{}{
		"parent_id":   menu.ParentID,
		"name":        menu.Name,
		"path":        menu.Path,
		"component":   menu.Component,
		"icon":        menu.Icon,
		"sort":        menu.Sort,
		"type":        menu.Type,
		"permission":  menu.Permission,
		"status":      menu.Status,
		"update_time": time.Now(),
	}).Error
	if err != nil {
		return errors.New("更新菜单失败")
	}
	return nil
}

// DeleteMenu 删除菜单
func (s *MenuService) DeleteMenu(id string) error {
	// 检查是否存在子菜单
	var count int64
	s.db.Model(&model.Menu{}).Where("parent_id = ?", id).Count(&count)
	if count > 0 {
		return errors.New("存在子菜单，无法删除")
	}

	// 删除菜单
	err := s.db.Delete(&model.Menu{}, id).Error
	if err != nil {
		return errors.New("删除菜单失败")
	}
	return nil
}
