package controller

import (
	"bufio"
	"fmt"
	"io"
	"mbs/config"
	"mbs/internal/database"
	"mbs/internal/module/car/car_logfile/service"
	"mbs/internal/utils/convert"
	"mbs/internal/utils/response"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// CarLogfileController 日志文件控制器
type CarLogfileController struct {
	CarLogfileService  service.ICarLogfileService
	uploadPath         string
	chunkSize          int
	downloadBufferSize int
}

// NewCarLogfileController 创建日志文件控制器并初始化路由
func NewCarLogfileController(viewRouter *gin.RouterGroup, systemRouter *gin.RouterGroup) *CarLogfileController {
	cfg := config.GetConfig()
	downloadBufferSize := cfg.LogFile.DownloadBufferSize
	if downloadBufferSize <= 0 {
		downloadBufferSize = 64 * 1024 // 默认64KB缓冲区
	}

	ctrl := &CarLogfileController{
		CarLogfileService:  service.NewCarLogfileService(nil),
		uploadPath:         cfg.LogFile.UploadPath,
		chunkSize:          cfg.LogFile.ChunkSize,
		downloadBufferSize: downloadBufferSize,
	}

	// 确保上传目录存在
	if err := os.MkdirAll(ctrl.uploadPath, 0755); err != nil {
		panic("创建上传目录失败: " + err.Error())
	}

	// 注册路由
	ctrl.registerRoutes(viewRouter, systemRouter)

	return ctrl
}

// registerRoutes 注册所有路由
func (pc *CarLogfileController) registerRoutes(viewRouter, systemRouter *gin.RouterGroup) {
	// 视图路由
	viewGroup := viewRouter.Group("/carlogfile")
	{
		viewGroup.GET("/index", pc.Index)
	}

	// API路由
	apiGroup := systemRouter.Group("/carlogfile")
	{
		apiGroup.GET("/tree", pc.GetDirectoryTree)
		apiGroup.GET("/list", pc.GetFileList)
		apiGroup.GET("/search", pc.SearchFiles)
		apiGroup.POST("/upload", pc.UploadFile)
		apiGroup.GET("/download", pc.DownloadFile)
		apiGroup.GET("/checksum", pc.GetFileChecksum)
		apiGroup.DELETE("/delete", pc.DeleteFile)
		apiGroup.POST("/delete/batch", pc.DeleteFilesBatch)
		apiGroup.POST("/mkdir", pc.CreateDirectory)
		apiGroup.GET("/preview", pc.PreviewFile)
	}
}

// Index 日志文件管理首页
func (pc *CarLogfileController) Index(c *gin.Context) {
	permission, _ := c.Get("permission")
	c.HTML(http.StatusOK, "list_car_logfile.html", permission)
}

// GetDirectoryTree 获取目录树
func (pc *CarLogfileController) GetDirectoryTree(c *gin.Context) {
	tree, err := pc.CarLogfileService.GetDirectoryTree(pc.uploadPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if tree == nil {
		tree = []service.FileInfo{}
	}
	response.Success(c, tree)
}

// validatePath 验证并清理路径，确保路径在允许的目录内
func (pc *CarLogfileController) validatePath(path string) (string, error) {
	cleanPath := filepath.Clean(path)
	absPath := filepath.Join(pc.uploadPath, cleanPath)

	if !filepath.IsAbs(pc.uploadPath) {
		absPath = "./" + absPath
	}

	if !strings.HasPrefix(absPath, pc.uploadPath) {
		return "", fmt.Errorf("访问路径非法")
	}

	return absPath, nil
}

// GetFileList 获取文件列表
func (pc *CarLogfileController) GetFileList(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		path = "/"
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "50"))

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		response.Error(c, "路径解码失败: "+err.Error())
		return
	}

	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	result, err := pc.CarLogfileService.GetFileList(absPath, page, pageSize)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if result == nil {
		result = &service.FileListResponse{
			Files:    []service.FileInfo{},
			Total:    0,
			Page:     page,
			PageSize: pageSize,
			HasMore:  false,
		}
	}
	response.Success(c, result)
}

// SearchFiles 搜索文件
func (pc *CarLogfileController) SearchFiles(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		response.Error(c, "搜索关键词不能为空")
		return
	}

	// 获取搜索路径参数，如果没有则使用根路径
	searchPath := c.Query("path")
	if searchPath == "" {
		searchPath = "./"
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "50"))

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(searchPath)
	if err != nil {
		response.Error(c, "路径解码失败: "+err.Error())
		return
	}

	// 验证路径安全性
	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	// 检查目录是否存在
	if _, err := os.Stat(absPath); err != nil {
		if os.IsNotExist(err) {
			response.Error(c, "搜索目录不存在")
		} else {
			response.Error(c, "访问搜索目录失败: "+err.Error())
		}
		return
	}

	result, err := pc.CarLogfileService.SearchFiles(absPath, keyword, page, pageSize)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	if result == nil {
		result = &service.FileListResponse{
			Files:    []service.FileInfo{},
			Total:    0,
			Page:     page,
			PageSize: pageSize,
			HasMore:  false,
		}
	}
	response.Success(c, result)
}

// UploadFile 上传文件
func (pc *CarLogfileController) UploadFile(c *gin.Context) {
	// 获取上传参数
	path := c.PostForm("path")
	fileName := c.PostForm("fileName")
	chunkIndex, _ := convert.ToInt(c.PostForm("chunkIndex"))
	totalChunks, _ := convert.ToInt(c.PostForm("totalChunks"))

	// 验证参数
	if path == "" || fileName == "" {
		response.Error(c, "参数不完整")
		return
	}

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		response.Error(c, "路径解码失败: "+err.Error())
		return
	}

	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	// 获取上传的文件
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, "获取上传文件失败: "+err.Error())
		return
	}
	defer file.Close()

	// 处理文件上传
	err = pc.CarLogfileService.UploadFileChunk(absPath, fileName, chunkIndex, totalChunks, file, header.Size)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DownloadFile 下载文件 - 优化版本
func (pc *CarLogfileController) DownloadFile(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		response.ErrorCode(c, http.StatusBadRequest, "文件路径不能为空")
		return
	}

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		response.ErrorCode(c, http.StatusBadRequest, "路径解码失败: "+err.Error())
		return
	}

	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.ErrorCode(c, http.StatusBadRequest, err.Error())
		return
	}

	// 检查文件是否存在
	fileInfo, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			response.ErrorCode(c, http.StatusNotFound, "文件不存在")
		} else {
			response.ErrorCode(c, http.StatusInternalServerError, "获取文件信息失败: "+err.Error())
		}
		return
	}

	// 如果是目录，返回错误
	if fileInfo.IsDir() {
		response.ErrorCode(c, http.StatusBadRequest, "不能下载目录")
		return
	}

	// 打开文件
	file, err := os.Open(absPath)
	if err != nil {
		response.ErrorCode(c, http.StatusBadRequest, "打开文件失败: "+err.Error())
		return
	}
	defer file.Close()

	// 获取文件信息
	fileSize := fileInfo.Size()
	fileName := filepath.Base(path)
	etag := fmt.Sprintf("\"%d-%d\"", fileSize, fileInfo.ModTime().Unix())

	// 设置基本响应头和缓存头
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Accept-Ranges", "bytes")
	c.Header("Cache-Control", "public, max-age=3600") // 缓存1小时
	c.Header("ETag", etag)

	// 检查If-None-Match头，支持304响应
	if match := c.GetHeader("If-None-Match"); match == etag {
		c.Status(http.StatusNotModified)
		return
	}

	// 检查是否为断点续传请求
	rangeHeader := c.GetHeader("Range")
	if rangeHeader != "" {
		pc.handleRangeRequest(c, file, rangeHeader, fileSize, fileName)
		return
	}

	// 如果不是断点续传请求，发送整个文件
	c.Header("Content-Length", fmt.Sprintf("%d", fileSize))
	reader := bufio.NewReaderSize(file, pc.downloadBufferSize)
	io.Copy(c.Writer, reader)
}

// handleRangeRequest 处理Range请求
func (pc *CarLogfileController) handleRangeRequest(c *gin.Context, file *os.File, rangeHeader string, fileSize int64, fileName string) {
	// 解析Range头
	start, end, err := pc.parseRangeHeader(rangeHeader, fileSize)
	if err != nil {
		response.Error(c, "Range请求格式错误: "+err.Error())
		return
	}

	// 定位到文件的指定位置
	_, err = file.Seek(start, io.SeekStart)
	if err != nil {
		response.Error(c, "文件定位失败: "+err.Error())
		return
	}

	// 设置断点续传响应头
	c.Status(http.StatusPartialContent)
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	c.Header("Content-Length", fmt.Sprintf("%d", end-start+1))

	// 使用缓冲读取器提高性能
	reader := bufio.NewReaderSize(file, pc.downloadBufferSize)

	// 发送指定长度的文件内容
	pc.copyWithBuffer(c.Writer, reader, end-start+1)
}

// parseRangeHeader 解析Range头
func (pc *CarLogfileController) parseRangeHeader(rangeHeader string, fileSize int64) (start, end int64, err error) {
	const bytesPrefix = "bytes="
	if !strings.HasPrefix(rangeHeader, bytesPrefix) {
		return 0, 0, fmt.Errorf("无效的Range头: %s", rangeHeader)
	}

	rangeStr := rangeHeader[len(bytesPrefix):]

	// 只处理第一个范围，忽略多范围请求以简化处理
	if idx := strings.Index(rangeStr, ","); idx != -1 {
		rangeStr = rangeStr[:idx]
	}

	rangeStr = strings.TrimSpace(rangeStr)
	i := strings.IndexByte(rangeStr, '-')
	if i < 0 {
		return 0, 0, fmt.Errorf("无效的范围格式: %s", rangeStr)
	}

	start, end = 0, fileSize-1

	if i > 0 {
		s, parseErr := strconv.ParseInt(rangeStr[:i], 10, 64)
		if parseErr != nil {
			return 0, 0, fmt.Errorf("无效的范围起始位置: %s", rangeStr[:i])
		}
		start = s
	}

	if i < len(rangeStr)-1 {
		e, parseErr := strconv.ParseInt(rangeStr[i+1:], 10, 64)
		if parseErr != nil {
			return 0, 0, fmt.Errorf("无效的范围结束位置: %s", rangeStr[i+1:])
		}
		end = e
	}

	// 验证范围的有效性
	if start < 0 || start >= fileSize || end < 0 || end >= fileSize || start > end {
		return 0, 0, fmt.Errorf("无效的范围: %d-%d", start, end)
	}

	return start, end, nil
}

// copyWithBuffer 使用缓冲区高效复制数据
func (pc *CarLogfileController) copyWithBuffer(dst io.Writer, src io.Reader, length int64) error {
	buffer := make([]byte, pc.downloadBufferSize)
	remaining := length

	for remaining > 0 {
		toRead := int64(len(buffer))
		if remaining < toRead {
			toRead = remaining
		}

		n, err := src.Read(buffer[:toRead])
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 {
			break
		}

		_, writeErr := dst.Write(buffer[:n])
		if writeErr != nil {
			return writeErr
		}

		remaining -= int64(n)

		if err == io.EOF {
			break
		}
	}

	return nil
}

// hasMenuPermission 校验当前用户是否拥有指定权限标识
// 注意：不能用中间件注入的 permission map —— 其生成按"请求URL的目录"做 path 前缀匹配，
// API 请求(/api/car/carlogfile/...)匹配不到任何菜单行（按钮节点的 path 列存的是 /view/... 前缀），
// 因此这里按视图目录 /view/car/carlogfile 显式查询（同 sys_param_controller.go 的 GetByPathPermission 模式）
func (pc *CarLogfileController) hasMenuPermission(c *gin.Context, perm string) bool {
	permMap, err := database.GetByPathPermission(c, "/view/car/carlogfile")
	if err != nil || permMap == nil {
		return false
	}
	_, ok := permMap[perm]
	return ok
}

// DeleteFile 删除文件或目录
func (pc *CarLogfileController) DeleteFile(c *gin.Context) {
	if !pc.hasMenuPermission(c, "delete") {
		response.ErrorWithCode(c, http.StatusForbidden, "权限不足，无法删除文件/目录")
		return
	}

	path := c.Query("path")
	if path == "" {
		response.Error(c, "路径不能为空")
		return
	}

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		response.Error(c, "路径解码失败: "+err.Error())
		return
	}

	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	err = pc.CarLogfileService.DeleteFile(absPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteFilesBatch 批量删除文件或目录
func (pc *CarLogfileController) DeleteFilesBatch(c *gin.Context) {
	if !pc.hasMenuPermission(c, "deleteBatch") {
		response.ErrorWithCode(c, http.StatusForbidden, "权限不足，无法批量删除")
		return
	}

	var req struct {
		Paths []string `json:"paths"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Paths == nil {
		response.Error(c, "参数错误：需要 paths 数组")
		return
	}

	deleted := 0
	for _, p := range req.Paths {
		if p == "" {
			continue
		}
		decodedPath, err := url.QueryUnescape(p)
		if err != nil {
			decodedPath = p
		}
		absPath, err := pc.validatePath(decodedPath)
		if err != nil {
			response.Error(c, "路径非法: "+decodedPath)
			return
		}
		if err := pc.CarLogfileService.DeleteFile(absPath); err != nil {
			response.Error(c, "删除失败: "+err.Error())
			return
		}
		deleted++
	}

	response.Success(c, gin.H{"deleted": deleted})
}

// CreateDirectory 创建新目录
func (pc *CarLogfileController) CreateDirectory(c *gin.Context) {
	var data struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}

	if err := c.ShouldBindJSON(&data); err != nil {
		response.Error(c, "参数错误")
		return
	}

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(data.Path)
	if err != nil {
		response.Error(c, "路径解码失败: "+err.Error())
		return
	}

	// 清理路径并确保安全性
	cleanName := filepath.Clean(data.Name)
	if cleanName == "." || cleanName == ".." {
		response.Error(c, "目录名称非法")
		return
	}

	// 验证基础路径
	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	// 构建完整路径
	absPath = filepath.Join(absPath, cleanName)

	// 确保最终路径仍在允许的目录内
	if !strings.HasPrefix(absPath, pc.uploadPath) {
		response.Error(c, "访问路径非法")
		return
	}

	// 检查目录是否已存在
	if _, err := os.Stat(absPath); err == nil {
		response.Error(c, "目录已存在")
		return
	}

	// 创建目录
	if err := os.MkdirAll(absPath, 0755); err != nil {
		response.Error(c, "创建目录失败: "+err.Error())
		return
	}

	response.Success(c, nil)
}

// GetFileChecksum 获取文件校验和
func (pc *CarLogfileController) GetFileChecksum(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		response.Error(c, "文件路径不能为空")
		return
	}

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		response.Error(c, "路径解码失败: "+err.Error())
		return
	}

	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.Error(c, err.Error())
		return
	}

	// 检查文件是否存在
	fileInfo, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			response.Error(c, "文件不存在")
		} else {
			response.Error(c, "获取文件信息失败: "+err.Error())
		}
		return
	}

	// 如果是目录，返回错误
	if fileInfo.IsDir() {
		response.Error(c, "不能计算目录的校验和")
		return
	}

	// 计算文件校验和
	checksum, err := pc.CarLogfileService.CalculateFileChecksum(absPath)
	if err != nil {
		response.Error(c, "计算文件校验和失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"md5":    checksum.MD5,
		"sha256": checksum.SHA256,
		"size":   fileInfo.Size(),
	})
}

// PreviewFile 预览文件内容
func (pc *CarLogfileController) PreviewFile(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		response.ErrorCode(c, http.StatusBadRequest, "文件路径不能为空")
		return
	}

	// 解码URL编码的路径参数
	decodedPath, err := url.QueryUnescape(path)
	if err != nil {
		response.ErrorCode(c, http.StatusBadRequest, "路径解码失败: "+err.Error())
		return
	}

	absPath, err := pc.validatePath(decodedPath)
	if err != nil {
		response.ErrorCode(c, http.StatusBadRequest, err.Error())
		return
	}

	// 检查文件是否存在
	fileInfo, err := os.Stat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			response.ErrorCode(c, http.StatusNotFound, "文件不存在")
		} else {
			response.ErrorCode(c, http.StatusInternalServerError, "获取文件信息失败: "+err.Error())
		}
		return
	}

	// 如果是目录，返回错误
	if fileInfo.IsDir() {
		response.ErrorCode(c, http.StatusBadRequest, "不能预览目录")
		return
	}

	// 获取文件扩展名
	ext := strings.ToLower(filepath.Ext(absPath))
	fileName := filepath.Base(absPath)

	// 判断文件类型
	isText := pc.isTextFile(ext)
	isImage := pc.isImageFile(ext)

	// 如果既不是文本文件也不是图片，返回错误
	if !isText && !isImage {
		response.ErrorCode(c, http.StatusBadRequest, "不支持预览此类型的文件")
		return
	}

	// 打开文件
	file, err := os.Open(absPath)
	if err != nil {
		response.ErrorCode(c, http.StatusInternalServerError, "打开文件失败: "+err.Error())
		return
	}
	defer file.Close()

	// 处理文本文件
	if isText {
		// 限制文本文件大小，防止过大的文件导致内存问题
		if fileInfo.Size() > 10*1024*1024 { // 限制为10MB
			response.ErrorCode(c, http.StatusBadRequest, "文本文件太大，不能预览")
			return
		}

		// 读取文件内容
		content, err := io.ReadAll(file)
		if err != nil {
			response.ErrorCode(c, http.StatusInternalServerError, "读取文件内容失败: "+err.Error())
			return
		}

		// 检测文件编码
		encoding := pc.detectEncoding(content)

		// 转换编码为UTF-8
		utf8Content, err := pc.convertToUTF8(content, encoding)
		if err != nil {
			response.ErrorCode(c, http.StatusInternalServerError, "转换文件编码失败: "+err.Error())
			return
		}

		// 设置响应头
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", "inline; filename="+fileName)
		c.Header("X-File-Encoding", encoding) // 添加编码信息到响应头

		// 返回文本内容
		c.String(http.StatusOK, string(utf8Content))
		return
	}

	// 处理图片文件
	if isImage {
		// 根据文件扩展名设置适当的MIME类型
		mimeType := pc.getImageMimeType(ext)

		// 设置响应头
		c.Header("Content-Type", mimeType)
		c.Header("Content-Disposition", "inline; filename="+fileName)
		c.Header("Cache-Control", "public, max-age=3600") // 缓存1小时

		// 发送图片数据
		c.File(absPath)
		return
	}
}

// detectEncoding 检测文件编码
func (pc *CarLogfileController) detectEncoding(content []byte) string {
	// 检查BOM标记
	if len(content) >= 3 && content[0] == 0xEF && content[1] == 0xBB && content[2] == 0xBF {
		return "UTF-8"
	}
	if len(content) >= 2 && content[0] == 0xFE && content[1] == 0xFF {
		return "UTF-16BE"
	}
	if len(content) >= 2 && content[0] == 0xFF && content[1] == 0xFE {
		return "UTF-16LE"
	}

	// 检查是否为UTF-8
	if pc.isUTF8(content) {
		return "UTF-8"
	}

	// 检查是否为GBK/GB2312
	if pc.isGBK(content) {
		return "GBK"
	}

	// 默认返回ANSI
	return "ANSI"
}

// isUTF8 检查是否为UTF-8编码
func (pc *CarLogfileController) isUTF8(content []byte) bool {
	for i := 0; i < len(content); {
		if content[i] < 0x80 {
			i++
			continue
		}
		if content[i] < 0xC2 {
			return false
		}
		if content[i] < 0xE0 {
			if i+1 >= len(content) || content[i+1]&0xC0 != 0x80 {
				return false
			}
			i += 2
		} else if content[i] < 0xF0 {
			if i+2 >= len(content) || content[i+1]&0xC0 != 0x80 || content[i+2]&0xC0 != 0x80 {
				return false
			}
			i += 3
		} else {
			return false
		}
	}
	return true
}

// isGBK 检查是否为GBK编码
func (pc *CarLogfileController) isGBK(content []byte) bool {
	for i := 0; i < len(content); {
		if content[i] < 0x80 {
			i++
			continue
		}
		if content[i] < 0x81 || content[i] > 0xFE {
			return false
		}
		if i+1 >= len(content) {
			return false
		}
		if content[i+1] < 0x40 || content[i+1] > 0xFE {
			return false
		}
		i += 2
	}
	return true
}

// convertToUTF8 将其他编码转换为UTF-8
func (pc *CarLogfileController) convertToUTF8(content []byte, encoding string) ([]byte, error) {
	switch encoding {
	case "UTF-8":
		return content, nil
	case "GBK":
		// 使用golang.org/x/text/encoding/simplifiedchinese包进行GBK到UTF-8的转换
		decoder := simplifiedchinese.GBK.NewDecoder()
		return decoder.Bytes(content)
	case "ANSI":
		// ANSI编码在Windows下通常是GBK
		decoder := simplifiedchinese.GBK.NewDecoder()
		return decoder.Bytes(content)
	default:
		// 对于未知编码，尝试使用GBK解码
		decoder := simplifiedchinese.GBK.NewDecoder()
		return decoder.Bytes(content)
	}
}

// isTextFile 判断是否为文本文件
func (pc *CarLogfileController) isTextFile(ext string) bool {
	textExtensions := []string{
		".txt", ".log", ".md", ".json", ".xml", ".html", ".htm", ".css", ".js",
		".ini", ".conf", ".sh", ".bat", ".cmd", ".py", ".java", ".c", ".cpp",
		".h", ".hpp", ".sql",
	}
	for _, e := range textExtensions {
		if ext == e {
			return true
		}
	}
	return false
}

// isImageFile 判断是否为图片文件
func (pc *CarLogfileController) isImageFile(ext string) bool {
	imageExtensions := []string{
		".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg",
	}
	for _, e := range imageExtensions {
		if ext == e {
			return true
		}
	}
	return false
}

// getImageMimeType 根据扩展名获取图片的MIME类型
func (pc *CarLogfileController) getImageMimeType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".bmp":
		return "image/bmp"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}
