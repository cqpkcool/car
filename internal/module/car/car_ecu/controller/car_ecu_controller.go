package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/car_ecu/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// CarEcuController 控制器控制器
type CarEcuController struct {
	CarEcuService service.ICarEcuService
}

// NewCarEcuController 创建控制器控制器并初始化路由
func NewCarEcuController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *CarEcuController {
	ctrl := &CarEcuController{
		CarEcuService: service.NewCarEcuService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/carecu")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/carecu")
	{
		apiGroup.POST("/index", ctrl.GetCarEcuList)
		apiGroup.GET("/detail/:id", ctrl.GetCarEcuInfo)
		apiGroup.POST("/add", ctrl.AddCarEcu)
		apiGroup.PUT("/edit", ctrl.EditCarEcu)
		apiGroup.DELETE("/delete/:id", ctrl.DeleteCarEcu)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
	}

	return ctrl
}

// Index 控制器管理首页
func (pc *CarEcuController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_car_ecu.html", permission)
}

// 添加控制器页面
func (pc *CarEcuController) Add(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "add_car_ecu.html", permission)
}

// EditPage 编辑控制器页面
func (pc *CarEcuController) Edit(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "edit_car_ecu.html", permission)
}

// DetailPage 详情页面
func (pc *CarEcuController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_car_ecu.html", gin.H{
		"title": "控制器详情",
	})
}

// GetCarEcuList 获取控制器列表
func (pc *CarEcuController) GetCarEcuList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	carecus, total, err := pc.CarEcuService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  carecus,
		"total": total,
	})
}

// GetCarEcuInfo 获取控制器详情
func (pc *CarEcuController) GetCarEcuInfo(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, "参数id格式错误")
		return
	}

	carEcu, err := pc.CarEcuService.Get(c, id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if carEcu == nil {
		response.Error(c, "控制器不存在")
		return
	}

	response.Success(c, carEcu)
}

// CreateCarEcu 创建控制器
func (pc *CarEcuController) AddCarEcu(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	carEcuMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	// 调用服务层添加参数
	err = pc.CarEcuService.Add(c, carEcuMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// UpdateCarEcu 更新控制器
func (pc *CarEcuController) EditCarEcu(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	carecuMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	// 验证id
	if id, ok := carecuMap["id"]; !ok {
		response.Error(c, "参数id不能为空")
		return
	} else {
		carecuMap["id"] = convert.ToInt64(id)
	}

	// 调用服务层更新参数
	err = pc.CarEcuService.Update(c, carecuMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteCarEcu 删除控制器
func (pc *CarEcuController) DeleteCarEcu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(c, "参数id格式错误")
		return
	}

	// 调用服务层删除参数
	err = pc.CarEcuService.Delete(c, id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入控制器
func (pc *CarEcuController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.CarEcuService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出控制器到Excel
func (pc *CarEcuController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.CarEcuService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.Error(c, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "控制器"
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
