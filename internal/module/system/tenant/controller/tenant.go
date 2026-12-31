package controller

import (
	"mbs/internal/database"
	model2 "mbs/internal/module/system/tenant/model"
	"mbs/internal/module/system/tenant/service"
	"mbs/internal/utils/response"
	"strconv"

	"net/http"

	"github.com/gin-gonic/gin"
)

// TenantController 租户控制器
type TenantController struct {
	tenantService *service.TenantService
}

// NewTenantController 创建租户控制器并初始化路由
func NewTenantController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *TenantController {
	ctrl := &TenantController{
		tenantService: service.NewTenantService(database.GetDB()),
	}

	// 视图路由
	tenantGroup := viewRouter.Group("/systenant")
	{
		tenantGroup.GET("/index", ctrl.Index)
		tenantGroup.GET("/add", ctrl.AddPage)
		tenantGroup.GET("/edit", ctrl.EditPage)
		tenantGroup.GET("/detail", ctrl.DetailPage)
	}

	// API路由
	systemGroup := systemRouter.Group("/systenant")
	{
		systemGroup.GET("/list", ctrl.GetTenantList)        // 租户列表
		systemGroup.POST("/create", ctrl.CreateTenant)      // 创建租户
		systemGroup.PUT("/update", ctrl.UpdateTenant)       // 更新租户
		systemGroup.DELETE("/delete", ctrl.DeleteTenant)    // 删除租户
		systemGroup.GET("/info", ctrl.GetTenantInfo)        // 获取租户信息
		systemGroup.GET("/config", ctrl.GetTenantConfig)    // 获取租户配置
		systemGroup.PUT("/config", ctrl.UpdateTenantConfig) // 更新租户配置
		systemGroup.PUT("/enable", ctrl.Enable)             // 启用租户
		systemGroup.PUT("/disable", ctrl.Disable)           // 禁用租户
	}

	return ctrl
}

// GetTenantList 获取租户列表
func (ctrl *TenantController) GetTenantList(c *gin.Context) {
	var query model2.TenantQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Error(c, "参数错误")
		return
	}
	// 特殊处理status参数
	statusStr := c.Query("status")
	if statusStr == "" {
		query.Status = -1
	}
	if query.PageSize == 0 {
		query.PageSize = 10
	}
	tenants, total, err := ctrl.tenantService.GetTenantList(query)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  tenants,
		"total": total,
	})
}

// CreateTenant 创建租户
func (ctrl *TenantController) CreateTenant(c *gin.Context) {
	var req model2.TenantCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误："+err.Error())
		return
	}

	tenant := &model2.Tenant{
		TenantName: req.TenantName,
		Status:     req.Status,
	}

	if err := ctrl.tenantService.CreateTenant(tenant); err != nil {
		response.Error(c, "创建租户失败："+err.Error())
		return
	}

	response.Success(c, nil)
}

// UpdateTenant 更新租户
func (ctrl *TenantController) UpdateTenant(c *gin.Context) {
	var req model2.TenantUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误："+err.Error())
		return
	}

	tenant := &model2.Tenant{
		ID:         req.ID,
		TenantName: req.TenantName,
		Status:     req.Status,
	}

	if err := ctrl.tenantService.UpdateTenant(tenant); err != nil {
		response.Error(c, "更新租户失败："+err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteTenant 删除租户
func (ctrl *TenantController) DeleteTenant(c *gin.Context) {
	var req model2.TenantIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误："+err.Error())
		return
	}

	// 删除租户
	if err := ctrl.tenantService.DeleteTenant(req.ID); err != nil {
		response.Error(c, "删除租户失败："+err.Error())
		return
	}

	response.Success(c, nil)
}

// ... existing code ...

// GetTenantConfig 获取租户配置
func (tc *TenantController) GetTenantConfig(c *gin.Context) {
	response.Success(c, gin.H{
		"maxUsers":   100,
		"maxStorage": 1024,
	})
}

// UpdateTenantConfig 更新租户配置
func (tc *TenantController) UpdateTenantConfig(c *gin.Context) {
	response.Success(c, nil)
}

// Enable 启用租户
func (ctrl *TenantController) Enable(c *gin.Context) {
	var req model2.TenantIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误："+err.Error())
		return
	}

	if err := ctrl.tenantService.EnableTenant(req.ID); err != nil {
		response.Error(c, "启用租户失败："+err.Error())
		return
	}

	response.Success(c, nil)
}

// Disable 禁用租户
func (ctrl *TenantController) Disable(c *gin.Context) {
	var req model2.TenantIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "参数错误："+err.Error())
		return
	}

	if err := ctrl.tenantService.DisableTenant(req.ID); err != nil {
		response.Error(c, "禁用租户失败："+err.Error())
		return
	}

	response.Success(c, nil)
}

// Index 租户管理首页
func (tc *TenantController) Index(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "tenant.html", permission)
}

// AddPage 新增租户页面
func (tc *TenantController) AddPage(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "add_tenant.html", permission)
}

// EditPage 编辑租户页面
func (tc *TenantController) EditPage(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "edit_tenant.html", permission)
}

// GetTenantInfo 获取租户信息
func (ctrl *TenantController) GetTenantInfo(c *gin.Context) {
	// 获取租户ID
	id, err := strconv.ParseInt(c.Query("id"), 10, 64)
	if err != nil {
		response.Error(c, "参数错误：租户ID无效")
		return
	}

	// 获取租户信息
	tenant, err := ctrl.tenantService.GetTenantByID(id)
	if err != nil {
		response.Error(c, "获取租户信息失败："+err.Error())
		return
	}

	response.Success(c, gin.H{
		"id":         tenant.ID,
		"tenantName": tenant.TenantName,
		"status":     tenant.Status,
	})
}

// DetailPage 租户详情页面
func (tc *TenantController) DetailPage(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "detail_tenant.html", permission)
}
