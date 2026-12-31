package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/ecuconfig/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// EcuconfigController ECU配置控制器
type EcuconfigController struct {
	EcuconfigService service.IEcuconfigService
}

// NewEcuconfigController 创建ECU配置控制器并初始化路由
func NewEcuconfigController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *EcuconfigController {
	ctrl := &EcuconfigController{
		EcuconfigService: service.NewEcuconfigService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/ecuconfig")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/ecuconfig")
	{
		apiGroup.POST("/index", ctrl.GetEcuconfigList)
		apiGroup.POST("/detail", ctrl.GetEcuconfigInfo)
		apiGroup.POST("/add", ctrl.AddEcuconfig)
		apiGroup.PUT("/edit", ctrl.EditEcuconfig)
		apiGroup.POST("/delete", ctrl.DeleteEcuconfig)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/fieldValues/:field", ctrl.GetFieldValues)
	}

	return ctrl
}

// Index ECU配置管理首页
func (pc *EcuconfigController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_ecuconfig.html", permission)
}

// 添加ECU配置页面
func (pc *EcuconfigController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_ecuconfig.html", gin.H{
		"title": "添加ECU配置",
	})
}

// EditPage 编辑ECU配置页面
func (pc *EcuconfigController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_ecuconfig.html", gin.H{
		"title": "编辑ECU配置",
	})
}

// DetailPage 详情页面
func (pc *EcuconfigController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_ecuconfig.html", gin.H{
		"title": "ECU配置详情",
	})
}

// GetEcuconfigList 获取ECU配置列表
func (pc *EcuconfigController) GetEcuconfigList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	ecuconfigs, total, err := pc.EcuconfigService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  ecuconfigs,
		"total": total,
	})
}

// GetEcuconfigInfo 获取ECU配置详情
func (pc *EcuconfigController) GetEcuconfigInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["typeCode"] == "" {
		response.Error(c, "缺少参数：车型系列")
		return
	}
	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["optionCode"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["ecutype"] == "" {
		response.Error(c, "缺少参数：ECU类型")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：ECU名称")
		return
	}
	ecuconfig, err := pc.EcuconfigService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if ecuconfig == nil {
		response.Error(c, "ECU配置不存在")
		return
	}

	response.Success(c, ecuconfig)
}

// CreateEcuconfig 创建ECU配置
func (pc *EcuconfigController) AddEcuconfig(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["typeCode"] == "" {
		response.Error(c, "缺少参数：车型系列")
		return
	}
	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["optionCode"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["ecutype"] == "" {
		response.Error(c, "缺少参数：ECU类型")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：ECU名称")
		return
	}
	// 调用服务层添加参数
	err = pc.EcuconfigService.Add(c, paramMap)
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

// UpdateEcuconfig 更新ECU配置
func (pc *EcuconfigController) EditEcuconfig(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["typeCode"] == "" {
		response.Error(c, "缺少参数：车型系列")
		return
	}
	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["optionCode"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["ecutype"] == "" {
		response.Error(c, "缺少参数：ECU类型")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：ECU名称")
		return
	}
	// 调用服务层更新参数
	err = pc.EcuconfigService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteEcuconfig 删除ECU配置
func (pc *EcuconfigController) DeleteEcuconfig(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["typeCode"] == "" {
		response.Error(c, "缺少参数：车型系列")
		return
	}
	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["optionCode"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["ecutype"] == "" {
		response.Error(c, "缺少参数：ECU类型")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：ECU名称")
		return
	}
	// 调用服务层删除参数
	err = pc.EcuconfigService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入ECU配置
func (pc *EcuconfigController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.EcuconfigService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出ECU配置到Excel
func (pc *EcuconfigController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.EcuconfigService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "ECU配置"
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

// GetFieldValues 获取指定字段的不重复值
func (pc *EcuconfigController) GetFieldValues(c *gin.Context) {
	field := c.Param("field")
	if field == "" {
		response.Error(c, "字段参数不能为空")
		return
	}

	values, err := pc.EcuconfigService.GetFieldValues(c, field)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, values)
}
