package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/vehicletype/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// VehicletypeController 车型任务控制器
type VehicletypeController struct {
	VehicletypeService service.IVehicletypeService
}

// NewVehicletypeController 创建车型任务控制器并初始化路由
func NewVehicletypeController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *VehicletypeController {
	ctrl := &VehicletypeController{
		VehicletypeService: service.NewVehicletypeService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/vehicletype")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/vehicletype")
	{
		apiGroup.POST("/index", ctrl.GetVehicletypeList)
		apiGroup.POST("/detail", ctrl.GetVehicletypeInfo)
		apiGroup.POST("/add", ctrl.AddVehicletype)
		apiGroup.PUT("/edit", ctrl.EditVehicletype)
		apiGroup.POST("/delete", ctrl.DeleteVehicletype)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		// 添加下拉数据接口
		apiGroup.GET("/dropdown/typeCode", ctrl.GetTypeCodeOptions)
		apiGroup.GET("/dropdown/carCode", ctrl.GetCarCodeOptions)
		apiGroup.GET("/dropdown/optionCode", ctrl.GetOptionCodeOptions)
		apiGroup.GET("/dropdown/ecutype", ctrl.GetEcutypeOptions)
		apiGroup.GET("/dropdown/ecuname", ctrl.GetEcunameOptions)
		apiGroup.GET("/dropdown/deviceType", ctrl.GetDeviceTypeOptions)
	}

	return ctrl
}

// Index 车型任务管理首页
func (pc *VehicletypeController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_vehicletype.html", permission)
}

// 添加车型任务页面
func (pc *VehicletypeController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_vehicletype.html", gin.H{
		"title": "添加车型任务",
	})
}

// EditPage 编辑车型任务页面
func (pc *VehicletypeController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_vehicletype.html", gin.H{
		"title": "编辑车型任务",
	})
}

// DetailPage 详情页面
func (pc *VehicletypeController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_vehicletype.html", gin.H{
		"title": "车型任务详情",
	})
}

// GetVehicletypeList 获取车型任务列表
func (pc *VehicletypeController) GetVehicletypeList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	vehicletypes, total, err := pc.VehicletypeService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  vehicletypes,
		"total": total,
	})
}

// GetVehicletypeInfo 获取车型任务详情
func (pc *VehicletypeController) GetVehicletypeInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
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
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["deviceType"] == "" {
		response.Error(c, "缺少参数：设备类型")
		return
	}
	vehicletype, err := pc.VehicletypeService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if vehicletype == nil {
		response.Error(c, "车型任务不存在")
		return
	}

	response.Success(c, vehicletype)
}

// CreateVehicletype 创建车型任务
func (pc *VehicletypeController) AddVehicletype(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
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
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["deviceType"] == "" {
		response.Error(c, "缺少参数：设备类型")
		return
	}
	// 调用服务层添加参数
	err = pc.VehicletypeService.Add(c, paramMap)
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

// UpdateVehicletype 更新车型任务
func (pc *VehicletypeController) EditVehicletype(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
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
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["deviceType"] == "" {
		response.Error(c, "缺少参数：设备类型")
		return
	}
	// 调用服务层更新参数
	err = pc.VehicletypeService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteVehicletype 删除车型任务
func (pc *VehicletypeController) DeleteVehicletype(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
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
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：控制器")
		return
	}
	if paramMap["deviceType"] == "" {
		response.Error(c, "缺少参数：设备类型")
		return
	}
	// 调用服务层删除参数
	err = pc.VehicletypeService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入车型任务
func (pc *VehicletypeController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.VehicletypeService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出车型任务到Excel
func (pc *VehicletypeController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.VehicletypeService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "车型任务"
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

// GetTypeCodeOptions 获取车型系列下拉选项
func (pc *VehicletypeController) GetTypeCodeOptions(c *gin.Context) {
	options, err := pc.VehicletypeService.GetTypeCodeOptions(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, options)
}

// GetCarCodeOptions 获取车型型号下拉选项
func (pc *VehicletypeController) GetCarCodeOptions(c *gin.Context) {
	options, err := pc.VehicletypeService.GetCarCodeOptions(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, options)
}

// GetOptionCodeOptions 获取车型状态下拉选项
func (pc *VehicletypeController) GetOptionCodeOptions(c *gin.Context) {
	options, err := pc.VehicletypeService.GetOptionCodeOptions(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, options)
}

// GetEcutypeOptions 获取控制器类型下拉选项
func (pc *VehicletypeController) GetEcutypeOptions(c *gin.Context) {
	options, err := pc.VehicletypeService.GetEcutypeOptions(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, options)
}

// GetEcunameOptions 获取控制器名称下拉选项
func (pc *VehicletypeController) GetEcunameOptions(c *gin.Context) {
	options, err := pc.VehicletypeService.GetEcunameOptions(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, options)
}

// GetDeviceTypeOptions 获取设备类型下拉选项
func (pc *VehicletypeController) GetDeviceTypeOptions(c *gin.Context) {
	options, err := pc.VehicletypeService.GetDeviceTypeOptions(c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, options)
}
