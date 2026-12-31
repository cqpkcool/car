package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/test/data_types_demo/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// DataTypesDemoController 数据类型的示例表控制器
type DataTypesDemoController struct {
	DataTypesDemoService service.IDataTypesDemoService
}

// NewDataTypesDemoController 创建数据类型的示例表控制器并初始化路由
func NewDataTypesDemoController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *DataTypesDemoController {
	ctrl := &DataTypesDemoController{
		DataTypesDemoService: service.NewDataTypesDemoService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/datatypesdemo")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/datatypesdemo")
	{
		apiGroup.POST("/index", ctrl.GetDataTypesDemoList)
		apiGroup.POST("/detail", ctrl.GetDataTypesDemoInfo)
		apiGroup.POST("/add", ctrl.AddDataTypesDemo)
		apiGroup.PUT("/edit", ctrl.EditDataTypesDemo)
		apiGroup.POST("/delete", ctrl.DeleteDataTypesDemo)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
	}

	return ctrl
}

// Index 数据类型的示例表管理首页
func (pc *DataTypesDemoController) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "list_data_types_demo.html", gin.H{
		"title": "数据类型的示例表管理",
	})
}

// 添加数据类型的示例表页面
func (pc *DataTypesDemoController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_data_types_demo.html", gin.H{
		"title": "添加数据类型的示例表",
	})
}

// EditPage 编辑数据类型的示例表页面
func (pc *DataTypesDemoController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_data_types_demo.html", gin.H{
		"title": "编辑数据类型的示例表",
	})
}

// DetailPage 详情页面
func (pc *DataTypesDemoController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_data_types_demo.html", gin.H{
		"title": "数据类型的示例表详情",
	})
}

// GetDataTypesDemoList 获取数据类型的示例表列表
func (pc *DataTypesDemoController) GetDataTypesDemoList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	datatypesdemos, total, err := pc.DataTypesDemoService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  datatypesdemos,
		"total": total,
	})
}

// GetDataTypesDemoInfo 获取数据类型的示例表详情
func (pc *DataTypesDemoController) GetDataTypesDemoInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	dataTypesDemo, err := pc.DataTypesDemoService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if dataTypesDemo == nil {
		response.Error(c, "数据类型的示例表不存在")
		return
	}

	response.Success(c, dataTypesDemo)
}

// CreateDataTypesDemo 创建数据类型的示例表
func (pc *DataTypesDemoController) AddDataTypesDemo(c *gin.Context) {
	// 获取表单数据
	paramMap, err := request.GetRequestParams(c)
	//err := c.Request.ParseMultipartForm(10 << 20) // 10MB 限制
	if err != nil {
		response.Error(c, "解析表单数据失败："+err.Error())
		return
	}

	// 调用服务层添加参数
	err = pc.DataTypesDemoService.Add(c, paramMap)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry ") {
			response.Error(c, "数据已存在")
		} else {
			response.Error(c, err.Error())
		}
		return
	}

	response.Success(c, nil)
}

// UpdateDataTypesDemo 更新数据类型的示例表
func (pc *DataTypesDemoController) EditDataTypesDemo(c *gin.Context) {
	// 获取表单数据
	err := c.Request.ParseMultipartForm(10 << 20) // 10MB 限制
	if err != nil {
		response.Error(c, "解析表单数据失败："+err.Error())
		return
	}

	// 创建参数映射
	paramMap := make(map[string]interface{})

	// 处理普通表单字段
	for key, values := range c.Request.PostForm {
		if len(values) > 0 {
			paramMap[key] = values[0]
		}
	}

	// 处理文件上传
	fileFields := []string{"binaryCol", "varbinaryCol", "tinyBlobCol", "blobCol", "mediumBlobCol", "longBlobCol"}
	for _, field := range fileFields {
		file, header, err := c.Request.FormFile(field)
		if err == nil && file != nil {
			// 读取文件内容
			fileData, err := io.ReadAll(file)
			if err != nil {
				file.Close()
				response.Error(c, "读取文件失败："+err.Error())
				return
			}
			file.Close()

			// 将文件内容添加到参数映射
			paramMap[field] = fileData

			// 可选：记录文件名
			paramMap[field+"_filename"] = header.Filename
		}
	}

	// 调用服务层更新参数
	err = pc.DataTypesDemoService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteDataTypesDemo 删除数据类型的示例表
func (pc *DataTypesDemoController) DeleteDataTypesDemo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	// 调用服务层删除参数
	err = pc.DataTypesDemoService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入数据类型的示例表
func (pc *DataTypesDemoController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.DataTypesDemoService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出数据类型的示例表到Excel
func (pc *DataTypesDemoController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.DataTypesDemoService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "数据类型的示例表"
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
