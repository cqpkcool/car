package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/e_obd/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// EObdController OBD信息控制器
type EObdController struct {
	EObdService service.IEObdService
}

// NewEObdController 创建OBD信息控制器并初始化路由
func NewEObdController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *EObdController {
	ctrl := &EObdController{
		EObdService: service.NewEObdService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/eobd")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/eobd")
	{
		apiGroup.POST("/index", ctrl.GetEObdList)
		apiGroup.POST("/detail", ctrl.GetEObdInfo)
		apiGroup.POST("/add", ctrl.AddEObd)
		apiGroup.PUT("/edit", ctrl.EditEObd)
		apiGroup.POST("/delete", ctrl.DeleteEObd)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/fieldValues/:field", ctrl.GetFieldValues)
	}

	return ctrl
}

// Index OBD信息管理首页
func (pc *EObdController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_e_obd.html", permission)
}

// 添加OBD信息页面
func (pc *EObdController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_e_obd.html", gin.H{
		"title": "添加OBD信息",
	})
}

// EditPage 编辑OBD信息页面
func (pc *EObdController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_e_obd.html", gin.H{
		"title": "编辑OBD信息",
	})
}

// DetailPage 详情页面
func (pc *EObdController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_e_obd.html", gin.H{
		"title": "OBD信息详情",
	})
}

// GetEObdList 获取OBD信息列表
func (pc *EObdController) GetEObdList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	eobds, total, err := pc.EObdService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  eobds,
		"total": total,
	})
}

// GetEObdInfo 获取OBD信息详情
func (pc *EObdController) GetEObdInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["vinCode"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	eObd, err := pc.EObdService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if eObd == nil {
		response.Error(c, "OBD信息不存在")
		return
	}

	response.Success(c, eObd)
}

// CreateEObd 创建OBD信息
func (pc *EObdController) AddEObd(c *gin.Context) {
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
	if paramMap["vinCode"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	// 调用服务层添加参数
	err = pc.EObdService.Add(c, paramMap)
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

// UpdateEObd 更新OBD信息
func (pc *EObdController) EditEObd(c *gin.Context) {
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
	if paramMap["vinCode"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	// 调用服务层更新参数
	err = pc.EObdService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteEObd 删除OBD信息
func (pc *EObdController) DeleteEObd(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["vinCode"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	// 调用服务层删除参数
	err = pc.EObdService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入OBD信息
func (pc *EObdController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.EObdService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出OBD信息到Excel
func (pc *EObdController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.EObdService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "OBD信息"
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
func (pc *EObdController) GetFieldValues(c *gin.Context) {
	field := c.Param("field")
	if field == "" {
		response.Error(c, "字段名不能为空")
		return
	}

	// 验证字段名是否合法，只允许特定字段
	allowedFields := map[string]string{
		"typeCode":   "TYPE_CODE",
		"carCode":    "CAR_CODE",
		"optionCode": "OPTION_CODE",
	}

	dbField, exists := allowedFields[field]
	if !exists {
		response.Error(c, "不支持的字段")
		return
	}

	values, err := pc.EObdService.GetDistinctFieldValues(c, dbField)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, values)
}
