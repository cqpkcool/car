package controller

import (
	"mbs/internal/database"
	"mbs/internal/module/system/menu/model"
	"mbs/internal/module/system/menu/service"
	"mbs/internal/utils/cache"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

// MenuController 菜单控制器
type MenuController struct {
	menuService *service.MenuService
}

// NewMenuController 创建菜单控制器并初始化路由
func NewMenuController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *MenuController {
	ctrl := &MenuController{
		menuService: service.NewMenuService(),
	}

	// 视图路由
	menuGroup := viewRouter.Group("/sysmenu")
	{
		menuGroup.GET("/index", ctrl.Index)
		menuGroup.GET("/add", ctrl.AddPage)
		menuGroup.GET("/edit", ctrl.Edit)
	}

	// API路由
	systemGroup := systemRouter.Group("/sysmenu")
	{
		systemGroup.GET("/list", ctrl.GetMenuList)
		systemGroup.GET("/info", ctrl.GetMenuInfo)
		systemGroup.POST("/create", ctrl.CreateMenu)
		systemGroup.PUT("/update", ctrl.UpdateMenu)
		systemGroup.DELETE("/delete", ctrl.DeleteMenu)
		systemGroup.GET("/tree", ctrl.GetMenuTree)
		systemGroup.GET("/alltree", ctrl.GetAllMenuTree)
	}

	return ctrl
}

// GetMenuTree 获取菜单树
func (mc *MenuController) GetMenuTree(c *gin.Context) {
	// 从上下文中获取用户ID
	userId, exists := c.Get("user_id")
	if !exists {
		response.Error(c, "未找到用户信息")
		return
	}

	menus, err := mc.menuService.GetUserMenus(userId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	err = cache.CacheUserMenuComponent(userId, menus)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, menus)
}

func (mc *MenuController) GetAllMenuTree(c *gin.Context) {
	menus, err := mc.menuService.GetAllMenus()
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, menus)
}

// Index 菜单页面
func (mc *MenuController) Index(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "menu.html", permission)
}

// GetMenuList 获取菜单列表
func (mc *MenuController) GetMenuList(c *gin.Context) {
	conditions, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数错误")
		return
	}
	menus, err := mc.menuService.GetMenuList(conditions)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, menus)
}

// GetMenuInfo 获取菜单详情
func (mc *MenuController) GetMenuInfo(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		response.Error(c, "菜单ID不能为空")
		return
	}

	menu, err := mc.menuService.GetMenuInfo(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, menu)
}

// CreateMenu 创建菜单
func (mc *MenuController) CreateMenu(c *gin.Context) {
	var menu model.Menu
	if err := c.ShouldBindJSON(&menu); err != nil {
		response.Error(c, "参数错误")
		return
	}

	err := mc.menuService.CreateMenu(&menu)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// UpdateMenu 更新菜单
func (mc *MenuController) UpdateMenu(c *gin.Context) {
	var menu model.Menu
	if err := c.ShouldBindJSON(&menu); err != nil {
		response.Error(c, "参数错误")
		return
	}

	err := mc.menuService.UpdateMenu(&menu)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// DeleteMenu 删除菜单
func (mc *MenuController) DeleteMenu(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		response.Error(c, "菜单ID不能为空")
		return
	}

	err := mc.menuService.DeleteMenu(id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// Edit 编辑菜单页面
func (mc *MenuController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_menu.html", gin.H{
		"title": "编辑菜单",
	})
}

// Update 更新菜单页面
func (mc *MenuController) Update(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "update.html", permission)
}

// AddPage 新增菜单页面
func (mc *MenuController) AddPage(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "add_menu.html", permission)
}
