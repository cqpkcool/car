package controller

import (
	"mbs/internal/database"
	model2 "mbs/internal/module/system/role/model"
	"mbs/internal/module/system/role/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RoleController 角色控制器
type RoleController struct {
	roleService *service.RoleService
}

// NewRoleController 创建角色控制器并初始化路由
func NewRoleController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *RoleController {
	ctrl := &RoleController{
		roleService: service.NewRoleService(database.GetDB()),
	}

	// 视图路由
	roleGroup := viewRouter.Group("/sysroles")
	{
		roleGroup.GET("/index", ctrl.Index)
		roleGroup.GET("/add", ctrl.AddPage)
		roleGroup.GET("/edit", ctrl.EditPage)
		roleGroup.GET("/assignMenu", ctrl.AssignMenuPage)
	}

	// API路由
	systemGroup := systemRouter.Group("/sysroles")
	{
		systemGroup.GET("/list", ctrl.GetRoleList)
		systemGroup.GET("/info", ctrl.GetRoleInfo)
		systemGroup.POST("/create", ctrl.CreateRole)
		systemGroup.PUT("/update", ctrl.UpdateRole)
		systemGroup.DELETE("/delete", ctrl.DeleteRole)
		systemGroup.GET("/roleMenuTreeData/:roleId", ctrl.GetRoleMenuTreeData)
		systemGroup.POST("/assignMenuSave", ctrl.AssignMenuSave)
	}

	return ctrl
}

// GetRoleList 获取角色列表
func (rc *RoleController) GetRoleList(c *gin.Context) {
	// 获取查询参数
	var query model2.RoleQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Error(c, "参数错误")
		return
	}

	// 设置状态值
	query.SetStatus(c.Query("status"))

	// 调用service层获取角色列表
	list, total, err := rc.roleService.GetRoleList(&query)
	if err != nil {
		response.Error(c, "获取角色列表失败")
		return
	}

	response.Success(c, gin.H{
		"list":  list,
		"total": total,
	})
}

// GetRoleInfo 获取角色信息
func (rc *RoleController) GetRoleInfo(c *gin.Context) {
	// 获取角色ID
	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		response.Error(c, "角色ID参数错误")
		return
	}

	// 获取租户ID
	//tenantID := c.GetInt64("tenant_id")
	//if tenantID == 0 {
	//	response.Error(c, "租户ID不能为空")
	//	return
	//}

	// 获取角色信息
	role, err := rc.roleService.GetRoleByID(id)
	if err != nil {
		response.Error(c, "获取角色信息失败")
		return
	}

	response.Success(c, role)
}

// CreateRole 创建角色
func (rc *RoleController) CreateRole(c *gin.Context) {
	var role model2.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		response.Error(c, err.Error())
		return
	}

	// 创建角色
	if err := rc.roleService.CreateRole(&role); err != nil {
		response.Error(c, "创建角色失败")
		return
	}

	response.Success(c, nil)
}

// UpdateRole 更新角色
func (rc *RoleController) UpdateRole(c *gin.Context) {
	var role model2.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		response.Error(c, "参数错误")
		return
	}

	// 验证角色是否存在
	_, err := rc.roleService.GetRoleByID(role.ID)
	if err != nil {
		response.Error(c, "角色不存在")
		return
	}

	if err := rc.roleService.UpdateRole(&role); err != nil {
		response.Error(c, "更新角色失败")
		return
	}

	response.Success(c, nil)
}

// DeleteRole 删除角色
func (rc *RoleController) DeleteRole(c *gin.Context) {
	// 获取角色ID
	paramMap, err := request.GetRequestParams(c)
	id := paramMap["id"]
	if err != nil {
		response.Error(c, "角色ID参数错误")
		return
	}

	// 删除角色
	if err := rc.roleService.DeleteRole(convert.ToInt64(id)); err != nil {
		response.Error(c, "删除角色失败")
		return
	}

	response.Success(c, nil)
}

// Index 角色管理首页
func (rc *RoleController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "role.html", permission)
}

// AddPage 角色新增页面
func (rc *RoleController) AddPage(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "add_role.html", permission)
}

// EditPage 角色编辑页面
func (rc *RoleController) EditPage(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "edit_role.html", permission)
}

// AssignMenuPage 角色分配菜单页面
func (rc *RoleController) AssignMenuPage(c *gin.Context) {
	// 获取角色ID
	roleId, err := strconv.ParseInt(c.Query("roleId"), 10, 64)
	if err != nil {
		response.Error(c, "角色ID参数错误")
		return
	}

	c.HTML(http.StatusOK, "assign_menu.html", gin.H{
		"title":  "分配菜单权限",
		"roleId": roleId,
	})
}

// GetRoleMenuTreeData 获取角色菜单树数据
func (rc *RoleController) GetRoleMenuTreeData(c *gin.Context) {
	// 获取角色ID
	roleId, err := strconv.ParseInt(c.Param("roleId"), 10, 64)
	if err != nil {
		response.Error(c, "角色ID参数错误")
		return
	}

	// 获取角色菜单树数据
	treeData, err := rc.roleService.GetRoleMenuTreeData(roleId)
	if err != nil {
		response.Error(c, "获取角色菜单树数据失败")
		return
	}

	response.Success(c, treeData)
}

// AssignMenuSave 保存角色菜单分配
func (rc *RoleController) AssignMenuSave(c *gin.Context) {
	var req struct {
		RoleID  string   `json:"roleId"`
		MenuIDs []string `json:"menuIds"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误")
		return
	}

	// 转换roleId为int64
	roleID, err := strconv.ParseInt(req.RoleID, 10, 64)
	if err != nil {
		response.Error(c, "角色ID格式错误")
		return
	}

	// 转换menuIds为[]int64
	menuIDs := make([]int64, len(req.MenuIDs))
	for i, idStr := range req.MenuIDs {
		menuIDs[i], err = strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Error(c, "菜单ID格式错误")
			return
		}
	}

	// 验证角色是否存在
	_, err = rc.roleService.GetRoleByID(roleID)
	if err != nil {
		response.Error(c, "角色不存在")
		return
	}

	// 保存角色菜单分配
	if err := rc.roleService.AssignRoleMenus(roleID, menuIDs); err != nil {
		response.Error(c, "保存角色菜单分配失败")
		return
	}

	response.Success(c, nil)
}
