package controller

import (
	"fmt"
	"io"
	"mbs/internal/database"
	"mbs/internal/module/car/softwarefilever/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/excel"
	"mbs/internal/utils/fileversion"
	"mbs/internal/utils/request"
	"mbs/internal/utils/response"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/gin-gonic/gin"
)

// SoftwarefileverController 软件版本控制器
type SoftwarefileverController struct {
	SoftwarefileverService service.ISoftwarefileverService
}

// NewSoftwarefileverController 创建软件版本控制器并初始化路由
func NewSoftwarefileverController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *SoftwarefileverController {
	ctrl := &SoftwarefileverController{
		SoftwarefileverService: service.NewSoftwarefileverService(database.GetDB()),
	}

	// 视图路由
	viewGroup := viewRouter.Group("/softwarefilever")
	{
		viewGroup.GET("/index", ctrl.Index)
		viewGroup.GET("/add", ctrl.Add)
		viewGroup.GET("/edit", ctrl.Edit)
		viewGroup.GET("/detail", ctrl.Detail)
	}

	// API路由
	apiGroup := systemRouter.Group("/softwarefilever")
	{
		apiGroup.POST("/index", ctrl.GetSoftwarefileverList)
		apiGroup.GET("/detail/:softwareName", ctrl.GetSoftwarefileverInfo)
		apiGroup.POST("/add", ctrl.AddSoftwarefilever)
		apiGroup.POST("/addWithFile", ctrl.AddSoftwarefileverWithFile)
		apiGroup.POST("/getVersion", ctrl.GetExeVersion)
		apiGroup.PUT("/edit", ctrl.EditSoftwarefilever)
		apiGroup.DELETE("/delete/:softwareName", ctrl.DeleteSoftwarefilever)
		apiGroup.POST("/delete/batch", ctrl.DeleteSoftwarefileverBatch)
		apiGroup.POST("/importExcel", ctrl.ImportFromExcel)
		apiGroup.POST("/exportExcel", ctrl.ExportToExcel)
		apiGroup.GET("/download/:softwareName", ctrl.DownloadFile)
	}

	return ctrl
}

// Index 软件版本管理首页
func (pc *SoftwarefileverController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_softwarefilever.html", permission)
}

// 添加软件版本页面
func (pc *SoftwarefileverController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "add_softwarefilever.html", gin.H{
		"title": "添加软件版本",
	})
}

// EditPage 编辑软件版本页面
func (pc *SoftwarefileverController) Edit(c *gin.Context) {
	c.HTML(http.StatusOK, "edit_softwarefilever.html", gin.H{
		"title": "编辑软件版本",
	})
}

// DetailPage 详情页面
func (pc *SoftwarefileverController) Detail(c *gin.Context) {
	c.HTML(http.StatusOK, "detail_softwarefilever.html", gin.H{
		"title": "软件版本详情",
	})
}

// GetSoftwarefileverList 获取软件版本列表
func (pc *SoftwarefileverController) GetSoftwarefileverList(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	data, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}
	pageInfo := convert.GetDefaultPageInfo(&data)
	searchCondition := convert.ExtractSearchCondition(&data, "searchCondition")
	softwarefilevers, total, err := pc.SoftwarefileverService.List(c, searchCondition, pageInfo)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":  softwarefilevers,
		"total": total,
	})
}

// GetSoftwarefileverInfo 获取软件版本详情
func (pc *SoftwarefileverController) GetSoftwarefileverInfo(c *gin.Context) {
	id := c.Param("softwareName")
	if id == "" {
		response.Error(c, "参数SoftwareName不能为空")
		return
	}

	softwarefilever, err := pc.SoftwarefileverService.Get(c, id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if softwarefilever == nil {
		response.Error(c, "软件版本不存在")
		return
	}

	response.Success(c, softwarefilever)
}

// CreateSoftwarefilever 创建软件版本
func (pc *SoftwarefileverController) AddSoftwarefilever(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	softwarefileverMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	// 调用服务层添加参数
	err = pc.SoftwarefileverService.Add(c, softwarefileverMap)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "Duplicate entry") {
			response.Error(c, "软件版本已存在")
			return
		}
		response.Error(c, errMsg)
		return
	}

	response.Success(c, nil)
}

// AddSoftwarefileverWithFile 使用文件上传方式添加软件版本
func (pc *SoftwarefileverController) AddSoftwarefileverWithFile(c *gin.Context) {
	// 1. 接收文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, "文件上传失败："+err.Error())
		return
	}
	defer file.Close()

	// 2. 校验文件类型
	filename := strings.ToLower(header.Filename)
	if !strings.HasSuffix(filename, ".exe") {
		response.Error(c, "只支持.exe格式的软件文件")
		return
	}

	// 3. 创建临时目录
	tempDir, err := os.MkdirTemp("", "software_upload")
	if err != nil {
		response.Error(c, "创建临时目录失败："+err.Error())
		return
	}
	defer os.RemoveAll(tempDir) // 函数结束时删除临时目录

	// 4. 保存文件到临时目录
	tempFilePath := filepath.Join(tempDir, header.Filename)
	tempFile, err := os.Create(tempFilePath)
	if err != nil {
		response.Error(c, "创建临时文件失败："+err.Error())
		return
	}
	defer tempFile.Close()

	_, err = io.Copy(tempFile, file)
	if err != nil {
		response.Error(c, "保存临时文件失败："+err.Error())
		return
	}

	// 5. 读取文件内容并获取版本信息
	tempFile.Close() // 关闭文件以便重新读取
	softwarever, err := fileversion.GetFileVersionFast(tempFilePath)
	softwarever = "V" + softwarever
	fileData, err := os.ReadFile(tempFilePath)
	if err != nil {
		response.Error(c, "读取文件失败："+err.Error())
		return
	}

	// 6. 直接使用二进制数据，不再转换为Base64
	// 原来的base64转换代码已移除

	// 7. 获取表单中的其他参数
	softwareName := c.PostForm("softwareName")
	name := c.PostForm("name")
	softwareFileName := c.PostForm("softwareFileName")
	instructions := c.PostForm("instructions")
	datetime := c.PostForm("datetime")

	// 8. 创建参数Map
	softwarefileverMap := map[string]interface{}{
		"softwareName":     softwareName,
		"name":             name,
		"softwarever":      softwarever,
		"softwareFileName": softwareFileName,
		"instructions":     instructions,
		"datetime":         datetime,
		"softwareFile":     fileData, // 直接使用二进制数据
	}

	// 9. 调用服务层添加参数
	err = pc.SoftwarefileverService.Add(c, softwarefileverMap)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "Duplicate entry") {
			response.Error(c, "软件版本已存在")
			return
		}
		response.Error(c, errMsg)
		return
	}

	response.Success(c, nil)
}

// GetExeVersion 获取EXE文件版本信息
func (pc *SoftwarefileverController) GetExeVersion(c *gin.Context) {
	// 1. 接收文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, "文件上传失败："+err.Error())
		return
	}
	defer file.Close()

	// 2. 校验文件类型
	filename := strings.ToLower(header.Filename)
	if !strings.HasSuffix(filename, ".exe") {
		response.Error(c, "只支持.exe格式的软件文件")
		return
	}

	// 3. 创建临时目录
	tempDir, err := os.MkdirTemp("", "software_version")
	if err != nil {
		response.Error(c, "创建临时目录失败："+err.Error())
		return
	}
	defer os.RemoveAll(tempDir) // 函数结束时删除临时目录

	// 4. 保存文件到临时目录
	tempFilePath := filepath.Join(tempDir, header.Filename)
	tempFile, err := os.Create(tempFilePath)
	if err != nil {
		response.Error(c, "创建临时文件失败："+err.Error())
		return
	}
	defer tempFile.Close()

	_, err = io.Copy(tempFile, file)
	if err != nil {
		response.Error(c, "保存临时文件失败："+err.Error())
		return
	}
	tempFile.Close() // 关闭文件以便执行命令

	// 5. 获取文件版本信息 - 使用跨平台库
	version := "未知版本"

	// 首先尝试使用纯Go实现的版本解析
	v, err := fileversion.GetExeVersion(tempFilePath)
	if err == nil && v != "" {
		version = v
	} else {
		// 如果纯Go实现失败，尝试使用操作系统特定的方法
		version = getFileVersionCrossPlatform(tempFilePath)
	}

	// 6. 返回版本信息
	response.Success(c, gin.H{
		"version": version,
		"file":    header.Filename,
	})
}

// getFileVersionCrossPlatform 使用跨平台方式获取文件版本
func getFileVersionCrossPlatform(filePath string) string {
	// 默认版本
	version := "未知版本"

	// 根据操作系统选择不同的版本获取方法
	switch runtime.GOOS {
	case "windows":
		// Windows系统使用PE文件解析
		v, err := getWindowsExeVersion(filePath)
		if err == nil && v != "" {
			version = v
		}
	case "linux", "darwin":
		// Linux/macOS系统尝试使用file命令
		v, err := getUnixFileVersion(filePath)
		if err == nil && v != "" {
			version = v
		}
	}

	return version
}

// getWindowsExeVersion 获取Windows EXE文件版本
func getWindowsExeVersion(filePath string) (string, error) {
	// 尝试使用Go执行PowerShell命令
	cmd := exec.Command("powershell", "-Command", fmt.Sprintf("(Get-Item '%s').VersionInfo.FileVersion", filePath))
	output, err := cmd.Output()
	if err != nil {
		// 如果PowerShell命令失败，尝试使用其他命令
		cmd = exec.Command("cmd", "/c", fmt.Sprintf("wmic datafile where name='%s' get Version /value", strings.ReplaceAll(filePath, "/", "\\")))
		output, err = cmd.Output()
		if err != nil {
			return "", err
		}
		// 解析WMIC输出
		versionLine := strings.TrimSpace(string(output))
		if strings.Contains(versionLine, "=") {
			parts := strings.Split(versionLine, "=")
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
		return "", fmt.Errorf("无法解析版本信息")
	}

	return strings.TrimSpace(string(output)), nil
}

// getUnixFileVersion 获取Unix系统下文件版本
func getUnixFileVersion(filePath string) (string, error) {
	// 在Unix系统上尝试使用file命令获取一些信息
	cmd := exec.Command("file", filePath)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// file命令输出中可能包含版本信息
	outputStr := string(output)

	// 尝试从输出中提取版本信息
	// 这只是一个示例，可能需要根据实际情况调整
	versionPattern := regexp.MustCompile(`version\s+(\d+\.\d+\.\d+\.\d+|\d+\.\d+\.\d+|\d+\.\d+)`)
	matches := versionPattern.FindStringSubmatch(outputStr)
	if len(matches) >= 2 {
		return matches[1], nil
	}

	return "", fmt.Errorf("无法从file命令输出中提取版本信息")
}

// UpdateSoftwarefilever 更新软件版本
func (pc *SoftwarefileverController) EditSoftwarefilever(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	softwarefileverMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	// 验证SoftwareName
	if softwareName, ok := softwarefileverMap["softwareName"]; !ok {
		response.Error(c, "参数SoftwareName不能为空")
		return
	} else {
		softwarefileverMap["softwareName"] = convert.ToInt64(softwareName)
	}

	// 调用服务层更新参数
	err = pc.SoftwarefileverService.Update(c, softwarefileverMap)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteSoftwarefilever 删除软件版本
func (pc *SoftwarefileverController) DeleteSoftwarefilever(c *gin.Context) {
	id := c.Param("softwareName")
	if id == "" {
		response.Error(c, "参数SoftwareName不能为空")
		return
	}

	// 调用服务层删除参数
	err := pc.SoftwarefileverService.Delete(c, id)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteSoftwarefileverBatch 批量删除软件版本
func (pc *SoftwarefileverController) DeleteSoftwarefileverBatch(c *gin.Context) {
	var req struct {
		Ids []string `json:"ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Ids) == 0 {
		response.Error(c, "参数错误：需要 ids 数组且不能为空")
		return
	}

	err := pc.SoftwarefileverService.DeleteBatch(c, req.Ids)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// ImportFromExcel 从Excel导入软件版本
func (pc *SoftwarefileverController) ImportFromExcel(c *gin.Context) {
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
	result, err := pc.SoftwarefileverService.ImportFromExcel(c, fileData)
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

// ExportToExcel 导出软件版本到Excel
func (pc *SoftwarefileverController) ExportToExcel(c *gin.Context) {
	// 使用工具函数获取请求参数并转换为 map[string]interface{}
	queryMap, err := request.GetRequestParams(c)
	if err != nil {
		response.Error(c, "参数解析错误")
		return
	}

	searchCondition := convert.ExtractSearchCondition(&queryMap, "searchCondition")
	// 导出Excel文件
	excelData, err := pc.SoftwarefileverService.ExportToExcel(c, searchCondition)
	if err != nil {
		response.Error(c, "导出失败："+err.Error())
		return
	}

	// 设置文件名
	date := c.Query("date")
	if date == "" {
		date = "软件版本"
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

// DownloadFile 下载软件文件
func (pc *SoftwarefileverController) DownloadFile(c *gin.Context) {
	softwareName := c.Param("softwareName")
	if softwareName == "" {
		response.Error(c, "参数SoftwareName不能为空")
		return
	}

	// 获取软件文件信息
	softwarefilever, err := pc.SoftwarefileverService.Get(c, softwareName)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if softwarefilever == nil {
		response.Error(c, "软件版本不存在")
		return
	}

	// 获取文件内容
	fileContent, err := pc.SoftwarefileverService.GetFileContent(c, softwareName)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	// 检查文件大小是否超过100MB
	if len(fileContent) > 100*1024*1024 {
		response.Error(c, "文件大小超过100MB限制")
		return
	}

	// 设置响应头
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", softwarefilever.SoftwareFileName))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Length", fmt.Sprintf("%d", len(fileContent)))
	c.Header("Cache-Control", "no-cache")

	// 发送文件内容
	c.Data(http.StatusOK, "application/octet-stream", fileContent)
}
