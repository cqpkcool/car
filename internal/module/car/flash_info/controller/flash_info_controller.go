package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/flash_info/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// FlashInfoController 刷写数据控制器
type FlashInfoController struct {
	FlashInfoService service.IFlashInfoService
}

// NewFlashInfoController 创建刷写数据控制器并初始化路由
func NewFlashInfoController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *FlashInfoController {
	ctrl := &FlashInfoController{
		FlashInfoService: service.NewFlashInfoService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/flashinfo")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/flashinfo")
	{
		apiGroup.POST("/index", ctrl.GetFlashInfoList)
		apiGroup.POST("/detail", ctrl.GetFlashInfoInfo)
		apiGroup.POST("/add", ctrl.AddFlashInfo)
		apiGroup.PUT("/edit", ctrl.EditFlashInfo)
		apiGroup.POST("/delete", ctrl.DeleteFlashInfo)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)

		// 添加新的API路由
		apiGroup.GET("/vehicleModels", ctrl.GetVehicleModels)
		apiGroup.GET("/vehicleStatus", ctrl.GetVehicleStatus)
		apiGroup.GET("/ecuModels", ctrl.GetEcuModels)
	}

	return ctrl
}

// Index 刷写数据管理首页
func (pc *FlashInfoController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_flash_info.html", permission)
}

// 添加刷写数据页面
func (pc *FlashInfoController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_flash_info.html", gin.H{
		"title": "添加刷写数据",
	})
}

// EditPage 编辑刷写数据页面
func (pc *FlashInfoController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_flash_info.html", gin.H{
		"title": "编辑刷写数据",
	})
}

// DetailPage 详情页面
func (pc *FlashInfoController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_flash_info.html", gin.H{
		"title": "刷写数据详情",
	})
}

// GetFlashInfoList 获取刷写数据列表
func (pc *FlashInfoController) GetFlashInfoList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	flashinfos, total, err := pc.FlashInfoService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  flashinfos,
		"total": total,
	})
}

// GetFlashInfoInfo 获取刷写数据详情
func (pc *FlashInfoController) GetFlashInfoInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["mClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["mCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["mEcuModel"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["mEcuVehicleId"] == "" {
		response.Error(c, "缺少参数：ECUID")
		return
	}
	flashInfo, err := pc.FlashInfoService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if flashInfo == nil {
		response.Error(c, "刷写数据不存在")
		return
	}

	response.Success(c, flashInfo)
}

// CreateFlashInfo 创建刷写数据
func (pc *FlashInfoController) AddFlashInfo(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["mClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["mCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["mEcuModel"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["mEcuVehicleId"] == "" {
		response.Error(c, "缺少参数：ECUID")
		return
	}
	// 调用服务层添加参数
	err = pc.FlashInfoService.Add(c, paramMap)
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

// UpdateFlashInfo 更新刷写数据
func (pc *FlashInfoController) EditFlashInfo(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["mClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["mCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["mEcuModel"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["mEcuVehicleId"] == "" {
		response.Error(c, "缺少参数：ECUID")
		return
	}
	// 调用服务层更新参数
	err = pc.FlashInfoService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteFlashInfo 删除刷写数据
func (pc *FlashInfoController) DeleteFlashInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["mClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["mCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["mEcuModel"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["mEcuVehicleId"] == "" {
		response.Error(c, "缺少参数：ECUID")
		return
	}
	// 调用服务层删除参数
	err = pc.FlashInfoService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// GetVehicleModels 获取不重复的车型型号列表
func (pc *FlashInfoController) GetVehicleModels(c *gin.Context) {
	models, err := pc.FlashInfoService.GetVehicleModels(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, models)
}

// GetVehicleStatus 获取不重复的车型状态列表
func (pc *FlashInfoController) GetVehicleStatus(c *gin.Context) {
	status, err := pc.FlashInfoService.GetVehicleStatus(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, status)
}

// GetEcuModels 获取不重复的控制器列表
func (pc *FlashInfoController) GetEcuModels(c *gin.Context) {
	models, err := pc.FlashInfoService.GetEcuModels(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, models)
}

// ImportFromExcel 从Excel导入刷写数据
func (pc *FlashInfoController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.FlashInfoService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出刷写数据到Excel
func (pc *FlashInfoController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.FlashInfoService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.Error(c, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "刷写数据"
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
