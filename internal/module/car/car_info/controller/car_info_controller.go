package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/car_info/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CarInfoController 车架号控制器
type CarInfoController struct {
	CarInfoService service.ICarInfoService
}

// NewCarInfoController 创建车架号控制器并初始化路由
func NewCarInfoController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *CarInfoController {
	ctrl := &CarInfoController{
		CarInfoService: service.NewCarInfoService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/carinfo")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/carinfo")
	{
		apiGroup.POST("/index", ctrl.GetCarInfoList)
		apiGroup.POST("/detail", ctrl.GetCarInfoInfo)
		apiGroup.POST("/add", ctrl.AddCarInfo)
		apiGroup.PUT("/edit", ctrl.EditCarInfo)
		apiGroup.POST("/delete", ctrl.DeleteCarInfo)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)

		// 下拉框数据接口
		apiGroup.GET("/vehicleTypes", ctrl.GetVehicleTypes)
		apiGroup.GET("/vehicleModels", ctrl.GetVehicleModels)
		apiGroup.GET("/vehicleStatus", ctrl.GetVehicleStatus)
		apiGroup.GET("/attributeCodes", ctrl.GetAttributeCodes)
	}

	return ctrl
}

// Index 车架号管理首页
func (pc *CarInfoController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_car_info.html", permission)
}

// 添加车架号页面
func (pc *CarInfoController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_car_info.html", gin.H{
		"title": "添加车架号",
	})
}

// EditPage 编辑车架号页面
func (pc *CarInfoController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_car_info.html", gin.H{
		"title": "编辑车架号",
	})
}

// DetailPage 详情页面
func (pc *CarInfoController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_car_info.html", gin.H{
		"title": "车架号详情",
	})
}

// GetCarInfoList 获取车架号列表
func (pc *CarInfoController) GetCarInfoList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")

	carinfos, total, err := pc.CarInfoService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  carinfos,
		"total": total,
	})
}

// GetCarInfoInfo 获取车架号详情
func (pc *CarInfoController) GetCarInfoInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["djVin"] == "" {
		response.Error(c, "缺少参数：车架号")
		return
	}
	if paramMap["djCxxl"] == "" {
		response.Error(c, "缺少参数：车型信息")
		return
	}
	if paramMap["djClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["djCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["djDatetime"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	carInfo, err := pc.CarInfoService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if carInfo == nil {
		response.Error(c, "车架号不存在")
		return
	}

	response.Success(c, carInfo)
}

// CreateCarInfo 创建车架号
func (pc *CarInfoController) AddCarInfo(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["djVin"] == "" {
		response.Error(c, "缺少参数：车架号")
		return
	}
	if paramMap["djCxxl"] == "" {
		response.Error(c, "缺少参数：车型信息")
		return
	}
	if paramMap["djClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["djCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["djDatetime"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	// 调用服务层添加参数
	err = pc.CarInfoService.Add(c, paramMap)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry ") {
			response.Error(c, "数据以存在")
		}
		return
	}

	response.Success(c, nil)
}

// UpdateCarInfo 更新车架号
func (pc *CarInfoController) EditCarInfo(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["djVin"] == "" {
		response.Error(c, "缺少参数：车架号")
		return
	}
	if paramMap["djCxxl"] == "" {
		response.Error(c, "缺少参数：车型信息")
		return
	}
	if paramMap["djClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["djCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["djDatetime"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	// 调用服务层更新参数
	err = pc.CarInfoService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteCarInfo 删除车架号
func (pc *CarInfoController) DeleteCarInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["djVin"] == "" {
		response.Error(c, "缺少参数：车架号")
		return
	}
	if paramMap["djCxxl"] == "" {
		response.Error(c, "缺少参数：车型信息")
		return
	}
	if paramMap["djClxh"] == "" {
		response.Error(c, "缺少参数：车型型号")
		return
	}
	if paramMap["djCxzt"] == "" {
		response.Error(c, "缺少参数：车型状态")
		return
	}
	if paramMap["djDatetime"] == "" {
		response.Error(c, "缺少参数：时间")
		return
	}
	// 调用服务层删除参数
	err = pc.CarInfoService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入车架号
func (pc *CarInfoController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.CarInfoService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出车架号到Excel
func (pc *CarInfoController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.CarInfoService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.Error(c, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "车架号"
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

// GetVehicleTypes 获取车型信息列表
func (pc *CarInfoController) GetVehicleTypes(c *gin.Context) {
	types, err := pc.CarInfoService.GetVehicleTypes(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, types)
}

// GetVehicleModels 获取车型型号列表
func (pc *CarInfoController) GetVehicleModels(c *gin.Context) {
	vehicleType := c.Query("vehicleType")
	if vehicleType == "" {
		response.Error(c, "车型信息不能为空")
		return
	}

	models, err := pc.CarInfoService.GetVehicleModels(c, vehicleType)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, models)
}

// GetVehicleStatus 获取车型状态列表
func (pc *CarInfoController) GetVehicleStatus(c *gin.Context) {
	vehicleModel := c.Query("vehicleModel")
	if vehicleModel == "" {
		response.Error(c, "车型型号不能为空")
		return
	}

	status, err := pc.CarInfoService.GetVehicleStatus(c, vehicleModel)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, status)
}

// GetAttributeCodes 获取定制编码列表
func (pc *CarInfoController) GetAttributeCodes(c *gin.Context) {
	codes, err := pc.CarInfoService.GetAttributeCodes(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, codes)
}
