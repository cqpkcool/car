package cache

import (
	"fmt"
	"mbs/internal/module/system/menu/model"
	"strings"
	"sync"
)

// 定义一个全局变量来存储内存缓存
var memoryCache = struct {
	sync.RWMutex
	data map[string]map[string]string
}{data: make(map[string]map[string]string)}

// GetMenuComponentMap 将菜单列表中按钮类型的Component转换为map结构
func GetMenuComponentMap(menus []model.Menu) map[string]string {
	componentMap := make(map[string]string)

	// 递归遍历菜单树
	var traverseMenu func(menu model.Menu)
	traverseMenu = func(menu model.Menu) {
		// 如果是按钮类型,添加到map
		if menu.Type > 1 && menu.Path != "" {
			componentMap[menu.Path] = menu.Path
		}

		// 递归遍历子菜单
		for _, child := range menu.Children {
			traverseMenu(*child)
		}
	}

	// 遍历所有菜单
	for _, menu := range menus {
		traverseMenu(menu)
	}

	return componentMap
}

// 缓存Component type=3的菜单到内存
func CacheUserMenuComponent(userId interface{}, menus []model.Menu) error {
	componentMap := GetMenuComponentMap(menus)
	cacheKey := fmt.Sprintf("user_menu_component_%v", userId)

	// 使用内存缓存
	memoryCache.Lock()
	defer memoryCache.Unlock()
	memoryCache.data[cacheKey] = componentMap

	return nil
}

func GetUserMenuComponent(userId interface{}) (map[string]string, error) {
	cacheKey := fmt.Sprintf("user_menu_component_%v", userId)

	// 从内存缓存中获取
	memoryCache.RLock()
	defer memoryCache.RUnlock()
	if result, ok := memoryCache.data[cacheKey]; ok {
		return result, nil
	}
	return nil, fmt.Errorf("no data found for user %v", userId)
}

// CheckUserPermission 检查用户是否有请求权限claims["user_id"]
func CheckUserPermission(userId interface{}, requestPath string) bool {
	if requestPath == "/system/menu/tree" {
		return true
	}
	// 获取用户菜单组件权限
	componentMap, err := GetUserMenuComponent(userId)
	if err != nil {
		return false
	}
	if component, ok := componentMap[requestPath]; ok {
		// 判断请求路径是否以组件路径结尾
		if strings.HasSuffix(requestPath, component) {
			return true
		}
	}
	return false
}
