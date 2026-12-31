package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/dmcuiqa_info/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// DmcuiqaInfoController 电机码IQA码控制器
type DmcuiqaInfoController struct {
	DmcuiqaInfoService service.IDmcuiqaInfoService
}

// NewDmcuiqaInfoController 创建电机码IQA码控制器并初始化路由
func NewDmcuiqaInfoController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *DmcuiqaInfoController {
	ctrl := &DmcuiqaInfoController{
		DmcuiqaInfoService: service.NewDmcuiqaInfoService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/dmcuiqainfo")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/dmcuiqainfo")
	{
		apiGroup.POST("/index", ctrl.GetDmcuiqaInfoList)
		apiGroup.POST("/detail", ctrl.GetDmcuiqaInfoInfo)
		apiGroup.POST("/add", ctrl.AddDmcuiqaInfo)
		apiGroup.PUT("/edit", ctrl.EditDmcuiqaInfo)
		apiGroup.POST("/delete", ctrl.DeleteDmcuiqaInfo)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/fieldValues/:field", ctrl.GetFieldValues)
	}

	return ctrl
}

// Index 电机码IQA码管理首页
func (pc *DmcuiqaInfoController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_dmcuiqa_info.html", permission)
}

// 添加电机码IQA码页面
func (pc *DmcuiqaInfoController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_dmcuiqa_info.html", gin.H{
		"title": "添加电机码IQA码",
	})
}

// EditPage 编辑电机码IQA码页面
func (pc *DmcuiqaInfoController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_dmcuiqa_info.html", gin.H{
		"title": "编辑电机码IQA码",
	})
}

// DetailPage 详情页面
func (pc *DmcuiqaInfoController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_dmcuiqa_info.html", gin.H{
		"title": "电机码IQA码详情",
	})
}

// GetDmcuiqaInfoList 获取电机码IQA码列表
func (pc *DmcuiqaInfoController) GetDmcuiqaInfoList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	dmcuiqainfos, total, err := pc.DmcuiqaInfoService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  dmcuiqainfos,
		"total": total,
	})
}

// GetDmcuiqaInfoInfo 获取电机码IQA码详情
func (pc *DmcuiqaInfoController) GetDmcuiqaInfoInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车辆型号")
		return
	}
	dmcuiqaInfo, err := pc.DmcuiqaInfoService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if dmcuiqaInfo == nil {
		response.Error(c, "电机码IQA码不存在")
		return
	}

	response.Success(c, dmcuiqaInfo)
}

// CreateDmcuiqaInfo 创建电机码IQA码
func (pc *DmcuiqaInfoController) AddDmcuiqaInfo(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车辆型号")
		return
	}
	// 调用服务层添加参数
	err = pc.DmcuiqaInfoService.Add(c, paramMap)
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

// UpdateDmcuiqaInfo 更新电机码IQA码
func (pc *DmcuiqaInfoController) EditDmcuiqaInfo(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车辆型号")
		return
	}
	// 调用服务层更新参数
	err = pc.DmcuiqaInfoService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteDmcuiqaInfo 删除电机码IQA码
func (pc *DmcuiqaInfoController) DeleteDmcuiqaInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["carCode"] == "" {
		response.Error(c, "缺少参数：车辆型号")
		return
	}
	// 调用服务层删除参数
	err = pc.DmcuiqaInfoService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入电机码IQA码
func (pc *DmcuiqaInfoController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.DmcuiqaInfoService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出电机码IQA码到Excel
func (pc *DmcuiqaInfoController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.DmcuiqaInfoService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "电机码IQA码"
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
func (pc *DmcuiqaInfoController) GetFieldValues(c *gin.Context) {
	field := c.Param("field")
	if field == "" {
		response.Error(c, "字段参数不能为空")
		return
	}

	values, err := pc.DmcuiqaInfoService.GetFieldValues(c, field)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, values)
}
