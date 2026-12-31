package controller

import (
	"io"
	"mbs/internal/database"
	"mbs/internal/module/mbs/mbs_program/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// MbsProgramController 节目制作控制器
type MbsProgramController struct {
	MbsProgramService service.IMbsProgramService
}

// NewMbsProgramController 创建节目制作控制器并初始化路由
func NewMbsProgramController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *MbsProgramController {
	ctrl := &MbsProgramController{
		MbsProgramService: service.NewMbsProgramService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/mbsprogram")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/mbsprogram")
	{
		apiGroup.POST("/index", ctrl.GetMbsProgramList)
		apiGroup.POST("/detail", ctrl.GetMbsProgramInfo)
		apiGroup.POST("/add", ctrl.AddMbsProgram)
		apiGroup.POST("/edit", ctrl.EditMbsProgram)
		apiGroup.POST("/delete", ctrl.DeleteMbsProgram)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
	}

	return ctrl
}

// Index 节目制作管理首页
func (pc *MbsProgramController) Index(c *gin.Context) {
	c.HTML(http.StatusOK, "content.html", gin.H{
		"title": "节目制作管理",
	})
}

// 添加节目制作页面
func (pc *MbsProgramController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_mbs_program.html", gin.H{
		"title": "添加节目制作",
	})
}

// EditPage 编辑节目制作页面
func (pc *MbsProgramController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_mbs_program.html", gin.H{
		"title": "编辑节目制作",
	})
}

// DetailPage 详情页面
func (pc *MbsProgramController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_mbs_program.html", gin.H{
		"title": "节目制作详情",
	})
}

// GetMbsProgramList 获取节目制作列表
func (pc *MbsProgramController) GetMbsProgramList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	mbsprograms, total, err := pc.MbsProgramService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  mbsprograms,
		"total": total,
	})
}

// GetMbsProgramInfo 获取节目制作详情
func (pc *MbsProgramController) GetMbsProgramInfo(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：节目ID")
		return
	}

	mbsProgram, err := pc.MbsProgramService.Get(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if mbsProgram == nil {
		response.Error(c, "节目制作不存在")
		return
	}

	response.Success(c, mbsProgram)
}

// CreateMbsProgram 创建节目制作
func (pc *MbsProgramController) AddMbsProgram(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["programName"] == "" {
		response.Error(c, "缺少参数：节目的名称")
		return
	}
	if paramMap["programContent"] == "" {
		response.Error(c, "缺少参数：节目内容")
		return
	}

	// 调用服务层添加参数，获取新创建记录的ID
	newID, err := pc.MbsProgramService.Add(c, paramMap)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry ") {
			response.Error(c, "数据以存在")
		} else {
			response.Error(c, err.Error())
		}
		return
	}

	// 返回新创建记录的ID
	response.Success(c, gin.H{
		"id": newID,
	})
}

// UpdateMbsProgram 更新节目制作
func (pc *MbsProgramController) EditMbsProgram(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：节目ID")
		return
	}
	if paramMap["programName"] == "" {
		response.Error(c, "缺少参数：节目的名称")
		return
	}
	if paramMap["programContent"] == "" {
		response.Error(c, "缺少参数：节目内容")
		return
	}

	// 调用服务层更新参数
	err = pc.MbsProgramService.Update(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteMbsProgram 删除节目制作
func (pc *MbsProgramController) DeleteMbsProgram(c *gin.Context) {
	paramMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	if paramMap["id"] == "" {
		response.Error(c, "缺少参数：节目ID")
		return
	}

	// 调用服务层删除参数
	err = pc.MbsProgramService.Delete(c, paramMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入节目制作
func (pc *MbsProgramController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.MbsProgramService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出节目制作到Excel
func (pc *MbsProgramController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.MbsProgramService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.ErrorCode(c, http.StatusNotFound, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "节目制作"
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
