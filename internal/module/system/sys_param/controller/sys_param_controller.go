package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/system/sys_param/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SysParamController 系统参数配置控制器
type SysParamController struct {
	SysParamService service.ISysParamService
}

// NewSysParamController 创建系统参数配置控制器并初始化路由
func NewSysParamController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *SysParamController {
	ctrl := &SysParamController{
		SysParamService: service.NewSysParamService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/sysparam")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/sysparam")
	{
		apiGroup.POST("/index", ctrl.GetSysParamList)
		apiGroup.POST("/detail", ctrl.GetSysParamInfo)
		apiGroup.GET("/value/:paramKey", ctrl.GetParamValue)
		apiGroup.POST("/add", ctrl.AddSysParam)
		apiGroup.PUT("/edit", ctrl.EditSysParam)
		apiGroup.POST("/delete", ctrl.DeleteSysParam)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
	}

	return ctrl
}

// Index 系统参数配置管理首页
func (pc *SysParamController) Index(c *gin.Context) {
	permission, err := database.GetPermission(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	c.HTML(http.StatusOK, "list_sys_param.html", permission)
}

// 添加系统参数配置页面
func (pc *SysParamController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_sys_param.html", gin.H{
		"title": "添加系统参数配置",
	})
}

// EditPage 编辑系统参数配置页面
func (pc *SysParamController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_sys_param.html", gin.H{
		"title": "编辑系统参数配置",
	})
}

// DetailPage 详情页面
func (pc *SysParamController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_sys_param.html", gin.H{
		"title": "系统参数配置详情",
	})
}

// GetSysParamList 获取系统参数配置列表
func (pc *SysParamController) GetSysParamList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	sysparams, total, err := pc.SysParamService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  sysparams,
		"total": total,
	})
}

// GetSysParamInfo 获取系统参数配置详情
func (pc *SysParamController) GetSysParamInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["paramKey"] == "" {
		response.Error(c, "缺少参数：参数键名")
		return
	}
	sysParam, err := pc.SysParamService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if sysParam == nil {
		response.Error(c, "系统参数配置不存在")
		return
	}

	response.Success(c, sysParam)
}

// GetParamValue 通过参数键获取参数值
func (pc *SysParamController) GetParamValue(c *gin.Context) {
	paramKey := c.Param("paramKey")
	if paramKey == "" {
		response.Error(c, "缺少参数：参数键名")
		return
	}

	paramMap := map[string]interface{}{
		"paramKey": paramKey,
	}

	sysParam, err := pc.SysParamService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if sysParam == nil {
		response.Error(c, "系统参数配置不存在")
		return
	}

	// 检查用户是否有权限访问该路径
	permission, err := database.GetByPathPermission(c, sysParam.ParamValue)
	if err != nil {
		response.Error(c, "权限检查失败")
		return
	}

	if permission == nil || len(permission) == 0 {
		response.ErrorWithCode(c, 403, "权限不足，无法访问该页面")
		return
	}

	// 只返回参数值
	response.Success(c, gin.H{
		"paramValue": sysParam.ParamValue,
	})
}

// CreateSysParam 创建系统参数配置
func (pc *SysParamController) AddSysParam(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["paramName"] == "" {
		response.Error(c, "缺少参数：参数名称")
		return
	}
	if paramMap["paramKey"] == "" {
		response.Error(c, "缺少参数：参数键名")
		return
	}
	// 调用服务层添加参数
	err = pc.SysParamService.Add(c, paramMap)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry ") {
			response.Error(c, "数据以存在")
		} else {
			response.Error(c, err.Error())
		}
		return
	}

	response.Success(c, nil)
}

// UpdateSysParam 更新系统参数配置
func (pc *SysParamController) EditSysParam(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["paramName"] == "" {
		response.Error(c, "缺少参数：参数名称")
		return
	}
	if paramMap["paramKey"] == "" {
		response.Error(c, "缺少参数：参数键名")
		return
	}
	// 调用服务层更新参数
	err = pc.SysParamService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteSysParam 删除系统参数配置
func (pc *SysParamController) DeleteSysParam(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["paramName"] == "" {
		response.Error(c, "缺少参数：参数名称")
		return
	}
	if paramMap["paramKey"] == "" {
		response.Error(c, "缺少参数：参数键名")
		return
	}
	// 调用服务层删除参数
	err = pc.SysParamService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入系统参数配置
func (pc *SysParamController) ImportFromExcel(c *gin.Context) {
	// 1. 接收文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, "文件上传失败："+err.Error())
		return
	}
	defer file.Close()

	// 2. 校验文件类型
	filename := strings.ToLower(header.Filename)
	if !strings.HasSuffix(filename, ".xlsx") && !strings.HasSuffix(filename, ".xls") {
		response.Error(c, "只支持.xlsx和.xls格式的Excel文件")
		return
	}

	// 检查文件大小（限制为10MB）
	if header.Size > 10*1024*1024 {
		response.Error(c, "文件大小不能超过10MB")
		return
	}

	// 3. 读取文件内容
	fileData, err := io.ReadAll(file)
	if err != nil {
		response.Error(c, "读取文件失败："+err.Error())
		return
	}

	// 检查文件数据是否为空
	if len(fileData) == 0 {
		response.Error(c, "上传的文件内容为空")
		return
	}

	// 4. 调用服务层方法处理导入
	result, err := pc.SysParamService.ImportFromExcel(c, fileData)
	if err != nil || result != nil {
		excel.SetExcelDownloadHeaders(c, result)
		return
	}
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}

// ExportToExcel 导出系统参数配置到Excel
func (pc *SysParamController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.SysParamService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "系统参数配置"
	}
	fileName := date + ".xlsx"

	// 设置响应头
	c.Header("Content-Type", "application/vnd.ms-excel")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Cache-Control", "no-cache")

	// 发送文件内容
	c.Data(http.StatusOK, "application/vnd.ms-excel", excelData)
}
