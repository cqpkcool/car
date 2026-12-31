package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/result_config_info2/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ResultConfigInfo2Controller 检测结果控制器
type ResultConfigInfo2Controller struct {
	ResultConfigInfo2Service service.IResultConfigInfo2Service
}

// NewResultConfigInfo2Controller 创建检测结果控制器并初始化路由
func NewResultConfigInfo2Controller(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *ResultConfigInfo2Controller {
	ctrl := &ResultConfigInfo2Controller{
		ResultConfigInfo2Service: service.NewResultConfigInfo2Service(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/resultconfiginfo2")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/resultconfiginfo2")
	{
		apiGroup.POST("/index", ctrl.GetResultConfigInfo2List)
		apiGroup.POST("/detail", ctrl.GetResultConfigInfo2Info)
		apiGroup.POST("/add", ctrl.AddResultConfigInfo2)
		apiGroup.PUT("/edit", ctrl.EditResultConfigInfo2)
		apiGroup.POST("/delete", ctrl.DeleteResultConfigInfo2)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/fieldValues/:field", ctrl.GetFieldValues)
	}

	return ctrl
}

// Index 检测结果管理首页
func (pc *ResultConfigInfo2Controller) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_result_config_info2.html", permission)
}

// 添加检测结果页面
func (pc *ResultConfigInfo2Controller) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_result_config_info2.html", gin.H{
		"title": "添加检测结果",
	})
}

// EditPage 编辑检测结果页面
func (pc *ResultConfigInfo2Controller) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_result_config_info2.html", gin.H{
		"title": "编辑检测结果",
	})
}

// DetailPage 详情页面
func (pc *ResultConfigInfo2Controller) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_result_config_info2.html", gin.H{
		"title": "检测结果详情",
	})
}

// GetResultConfigInfo2List 获取检测结果列表
func (pc *ResultConfigInfo2Controller) GetResultConfigInfo2List(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	resultconfiginfo2s, total, err := pc.ResultConfigInfo2Service.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  resultconfiginfo2s,
		"total": total,
	})
}

// GetResultConfigInfo2Info 获取检测结果详情
func (pc *ResultConfigInfo2Controller) GetResultConfigInfo2Info(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["vin"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	if paramMap["creationDate"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	resultConfigInfo2, err := pc.ResultConfigInfo2Service.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if resultConfigInfo2 == nil {
		response.Error(c, "检测结果不存在")
		return
	}

	response.Success(c, resultConfigInfo2)
}

// CreateResultConfigInfo2 创建检测结果
func (pc *ResultConfigInfo2Controller) AddResultConfigInfo2(c *gin.Context) {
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
	if paramMap["vin"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	if paramMap["creationDate"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	// 调用服务层添加参数
	err = pc.ResultConfigInfo2Service.Add(c, paramMap)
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

// UpdateResultConfigInfo2 更新检测结果
func (pc *ResultConfigInfo2Controller) EditResultConfigInfo2(c *gin.Context) {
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
	if paramMap["vin"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	if paramMap["creationDate"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	// 调用服务层更新参数
	err = pc.ResultConfigInfo2Service.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteResultConfigInfo2 删除检测结果
func (pc *ResultConfigInfo2Controller) DeleteResultConfigInfo2(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
		return
	}
	if paramMap["vin"] == "" {
		response.Error(c, "缺少参数：VIN码")
		return
	}
	if paramMap["creationDate"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	// 调用服务层删除参数
	err = pc.ResultConfigInfo2Service.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入检测结果
func (pc *ResultConfigInfo2Controller) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.ResultConfigInfo2Service.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出检测结果到Excel
func (pc *ResultConfigInfo2Controller) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.ResultConfigInfo2Service.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "检测结果"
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
func (pc *ResultConfigInfo2Controller) GetFieldValues(c *gin.Context) {
	field := c.Param("field")
	if field == "" {
		response.Error(c, "字段参数不能为空")
		return
	}

	values, err := pc.ResultConfigInfo2Service.GetFieldValues(c, field)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, values)
}
