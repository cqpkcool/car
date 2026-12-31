package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/stream/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// StreamController 数据流控制器
type StreamController struct {
	StreamService service.IStreamService
}

// NewStreamController 创建数据流控制器并初始化路由
func NewStreamController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *StreamController {
	ctrl := &StreamController{
		StreamService: service.NewStreamService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/stream")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/stream")
	{
		apiGroup.POST("/index", ctrl.GetStreamList)
		apiGroup.POST("/detail", ctrl.GetStreamInfo)
		apiGroup.POST("/add", ctrl.AddStream)
		apiGroup.PUT("/edit", ctrl.EditStream)
		apiGroup.POST("/delete", ctrl.DeleteStream)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/fieldValues/:field", ctrl.GetFieldValues)
	}

	return ctrl
}

// Index 数据流管理首页
func (pc *StreamController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_stream.html", permission)
}

// 添加数据流页面
func (pc *StreamController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_stream.html", gin.H{
		"title": "添加数据流",
	})
}

// EditPage 编辑数据流页面
func (pc *StreamController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_stream.html", gin.H{
		"title": "编辑数据流",
	})
}

// DetailPage 详情页面
func (pc *StreamController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_stream.html", gin.H{
		"title": "数据流详情",
	})
}

// GetStreamList 获取数据流列表
func (pc *StreamController) GetStreamList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	streams, total, err := pc.StreamService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  streams,
		"total": total,
	})
}

// GetStreamInfo 获取数据流详情
func (pc *StreamController) GetStreamInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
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
	if paramMap["pcode"] == "" {
		response.Error(c, "缺少参数：代码")
		return
	}
	stream, err := pc.StreamService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if stream == nil {
		response.Error(c, "数据流不存在")
		return
	}

	response.Success(c, stream)
}

// CreateStream 创建数据流
func (pc *StreamController) AddStream(c *gin.Context) {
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
	if paramMap["ecutype"] == "" {
		response.Error(c, "缺少参数：ECU类型")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：ECU名称")
		return
	}
	if paramMap["pcode"] == "" {
		response.Error(c, "缺少参数：代码")
		return
	}
	// 调用服务层添加参数
	err = pc.StreamService.Add(c, paramMap)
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

// UpdateStream 更新数据流
func (pc *StreamController) EditStream(c *gin.Context) {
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
	if paramMap["ecutype"] == "" {
		response.Error(c, "缺少参数：ECU类型")
		return
	}
	if paramMap["ecuname"] == "" {
		response.Error(c, "缺少参数：ECU名称")
		return
	}
	if paramMap["pcode"] == "" {
		response.Error(c, "缺少参数：代码")
		return
	}
	// 调用服务层更新参数
	err = pc.StreamService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteStream 删除数据流
func (pc *StreamController) DeleteStream(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：序号")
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
	if paramMap["pcode"] == "" {
		response.Error(c, "缺少参数：代码")
		return
	}
	// 调用服务层删除参数
	err = pc.StreamService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入数据流
func (pc *StreamController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.StreamService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出数据流到Excel
func (pc *StreamController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.StreamService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "数据流"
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
func (pc *StreamController) GetFieldValues(c *gin.Context) {
	field := c.Param("field")
	if field == "" {
		response.Error(c, "字段参数不能为空")
		return
	}

	values, err := pc.StreamService.GetFieldValues(c, field)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, values)
}
