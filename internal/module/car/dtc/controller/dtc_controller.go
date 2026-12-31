package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/dtc/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// DtcController 故障码控制器
type DtcController struct {
	DtcService service.IDtcService
}

// NewDtcController 创建故障码控制器并初始化路由
func NewDtcController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *DtcController {
	ctrl := &DtcController{
		DtcService: service.NewDtcService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/dtc")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/dtc")
	{
		apiGroup.POST("/index", ctrl.GetDtcList)
		apiGroup.POST("/detail", ctrl.GetDtcInfo)
		apiGroup.POST("/add", ctrl.AddDtc)
		apiGroup.PUT("/edit", ctrl.EditDtc)
		apiGroup.POST("/delete", ctrl.DeleteDtc)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/fieldValues/:field", ctrl.GetFieldValues)
	}

	return ctrl
}

// Index 故障码管理首页
func (pc *DtcController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_dtc.html", permission)
}

// 添加故障码页面
func (pc *DtcController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_dtc.html", gin.H{
		"title": "添加故障码",
	})
}

// EditPage 编辑故障码页面
func (pc *DtcController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_dtc.html", gin.H{
		"title": "编辑故障码",
	})
}

// DetailPage 详情页面
func (pc *DtcController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_dtc.html", gin.H{
		"title": "故障码详情",
	})
}

// GetDtcList 获取故障码列表
func (pc *DtcController) GetDtcList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	dtcs, total, err := pc.DtcService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  dtcs,
		"total": total,
	})
}

// GetDtcInfo 获取故障码详情
func (pc *DtcController) GetDtcInfo(c *gin.Context) {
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
	if paramMap["dcode"] == "" {
		response.Error(c, "缺少参数：编码")
		return
	}
	dtc, err := pc.DtcService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if dtc == nil {
		response.Error(c, "故障码不存在")
		return
	}

	response.Success(c, dtc)
}

// CreateDtc 创建故障码
func (pc *DtcController) AddDtc(c *gin.Context) {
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
	if paramMap["dcode"] == "" {
		response.Error(c, "缺少参数：编码")
		return
	}
	// 调用服务层添加参数
	err = pc.DtcService.Add(c, paramMap)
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

// UpdateDtc 更新故障码
func (pc *DtcController) EditDtc(c *gin.Context) {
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
	if paramMap["dcode"] == "" {
		response.Error(c, "缺少参数：编码")
		return
	}
	// 调用服务层更新参数
	err = pc.DtcService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteDtc 删除故障码
func (pc *DtcController) DeleteDtc(c *gin.Context) {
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
	if paramMap["dcode"] == "" {
		response.Error(c, "缺少参数：编码")
		return
	}
	// 调用服务层删除参数
	err = pc.DtcService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入故障码
func (pc *DtcController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.DtcService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出故障码到Excel
func (pc *DtcController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.DtcService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "故障码"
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
func (pc *DtcController) GetFieldValues(c *gin.Context) {
	field := c.Param("field")
	if field == "" {
		response.Error(c, "字段参数不能为空")
		return
	}

	values, err := pc.DtcService.GetFieldValues(c, field)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, values)
}
