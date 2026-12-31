package database

import (
	menuModel "mbs/internal/module/system/menu/model"
	"mbs/internal/utils/convert"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetPermission(c *gin.Context) (map[string]interface{}, error) {
	var menuList []*menuModel.Menu
	urlPath := strings.ToLower(strings.TrimSpace(c.Request.URL.Path))
	urlPath = path.Dir(urlPath) + "/"
	err := GetDB().WithContext(c.Request.Context()).Model(&menuModel.Menu{}).
		Joins("left join sys_role_menu rm ON sys_menu.id = rm.menu_id").
		Joins("left join sys_user_role ur ON rm.role_id = ur.role_id").
		Where("ur.user_id = ?", convert.GetContextInt64(c, "user_id")).
		Where("sys_menu.status = 1").
		Where("sys_menu.path is not null").
		Where("LENGTH(permission)>0").
		Where("sys_menu.Id in(SELECT ID from sys_menu where path like ?)", urlPath+"%").
		Order("sys_menu.sort,sys_menu.id").
		Find(&menuList).Error
	if err != nil {
		return nil, err
	}
	menuMap := make(map[string]interface{})
	for _, menu := range menuList {
		menuMap[menu.Permission] = menu.Path
		menuMap[menu.Permission+"_api"] = menu.Component
	}
	return menuMap, nil
}

func GetByPathPermission(c *gin.Context, urlPath string) (map[string]interface{}, error) {
	var menuList []*menuModel.Menu
	err := GetDB().WithContext(c.Request.Context()).Model(&menuModel.Menu{}).
		Joins("left join sys_role_menu rm ON sys_menu.id = rm.menu_id").
		Joins("left join sys_user_role ur ON rm.role_id = ur.role_id").
		Where("ur.user_id = ?", convert.GetContextInt64(c, "user_id")).
		Where("sys_menu.status = 1").
		Where("sys_menu.path is not null").
		Where("LENGTH(permission)>0").
		Where("sys_menu.Id in(SELECT ID from sys_menu where path like ?)", urlPath+"%").
		Order("sys_menu.sort,sys_menu.id").
		Find(&menuList).Error
	if err != nil {
		return nil, err
	}
	menuMap := make(map[string]interface{})
	for _, menu := range menuList {
		menuMap[menu.Permission] = menu.Path
		menuMap[menu.Permission+"_api"] = menu.Component
	}
	return menuMap, nil
}
