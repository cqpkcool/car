package controller

import (
	"fmt"
	"image"
	"image/jpeg"
	"mbs/internal/module/mbs/file/service"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nfnt/resize"
)

type FileController struct {
	fileService *service.FileService
}

// FilePage 文件管理页面
func (c *FileController) FilePage(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "file.html", nil)
}

// GetDirTree 获取目录树
func (c *FileController) GetDirTree(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	files, err := c.fileService.GetUserDirs(username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	if files == nil {
		files = make([]*service.FileInfo, 0)
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": files})
}

// GetProgramDirs 获取节目专用目录列表（简化版，用于下拉选择）
func (c *FileController) GetProgramDirs(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}

	dirs, err := c.fileService.GetProgramDirectories(username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	if dirs == nil {
		dirs = make([]*service.ProgramDirectory, 0)
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": dirs})
}

// CreateDir 创建目录
func (c *FileController) CreateDir(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	name := ctx.PostForm("name")
	if name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "目录名不能为空"})
		return
	}

	path := ctx.PostForm("path")
	dirPath := name
	if path != "" {
		dirPath = filepath.Join(path, name)
	}

	err := c.fileService.CreateDir(username, dirPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "创建成功"})
}

// DeleteDir 删除目录
func (c *FileController) DeleteDir(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	dirPath := ctx.Query("path")
	if dirPath == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "目录路径不能为空"})
		return
	}

	err := c.fileService.DeleteDir(username, dirPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "删除成功"})
}

// MoveFile 移动文件或目录
func (c *FileController) MoveFile(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	oldPath := ctx.PostForm("oldPath")
	newPath := ctx.PostForm("newPath")
	if oldPath == "" || newPath == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "源路径和目标路径不能为空"})
		return
	}

	err := c.fileService.MoveFile(username, oldPath, newPath)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "移动成功"})
}

// GetFileList 获取文件列表
func (c *FileController) GetFileList(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	path := ctx.Query("path")
	files, err := c.fileService.GetFileListByPath(username, path)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	if files == nil {
		files = make([]*service.FileInfo, 0)
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": files})
}

// NewFileController 创建文件控制器并注册路由
func NewFileController(viewRouter, apiRouter *gin.RouterGroup) *FileController {
	ctrl := &FileController{
		fileService: service.NewFileService(),
	}

	// 视图路由组
	viewGroup := viewRouter.Group("/file")
	{
		viewGroup.GET("index", ctrl.FilePage)
	}

	// API路由组
	apiGroup := apiRouter.Group("/file")
	{
		apiGroup.GET("/list", ctrl.GetFileList)
		apiGroup.GET("/dirTree", ctrl.GetDirTree)
		apiGroup.GET("/programDirs", ctrl.GetProgramDirs) // 节目专用目录接口
		apiGroup.GET("/storage", ctrl.GetStorageInfo)
		apiGroup.GET("/admin/check-quota", ctrl.CheckUserQuota) // 管理员检查配额接口
		apiGroup.POST("/createDir", ctrl.CreateDir)
		apiGroup.DELETE("/deleteDir", ctrl.DeleteDir)
		apiGroup.POST("/move", ctrl.MoveFile)
		apiGroup.POST("/uploads", ctrl.UploadFileWithResume)
		apiGroup.DELETE("/delete", ctrl.DeleteFile)
		apiGroup.POST("/batch-delete", ctrl.BatchDeleteFiles)
		apiGroup.GET("/download", ctrl.DownloadFile)
		apiGroup.GET("/preview", ctrl.PreviewFile)
		apiGroup.GET("/thumbnail", ctrl.GetThumbnail)
	}

	return ctrl
}

// DeleteFile 删除文件
func (c *FileController) DeleteFile(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	path := ctx.Query("path")
	if path == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "文件路径不能为空"})
		return
	}

	err := c.fileService.DeleteFile(username, path)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "删除成功"})
}

// BatchDeleteFiles 批量删除文件
func (c *FileController) BatchDeleteFiles(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	var req struct {
		Paths []string `json:"paths"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "请求参数错误"})
		return
	}

	if len(req.Paths) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "文件路径不能为空"})
		return
	}

	// 批量删除文件
	var failedPaths []string
	for _, path := range req.Paths {
		err := c.fileService.DeleteFile(username, path)
		if err != nil {
			failedPaths = append(failedPaths, path)
		}
	}

	if len(failedPaths) > 0 {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code": 1,
			"msg":  fmt.Sprintf("部分文件删除失败: %v", failedPaths),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "批量删除成功"})
}

// DownloadFile 下载文件
func (c *FileController) DownloadFile(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	path := ctx.Query("path")
	if path == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "文件路径不能为空"})
		return
	}

	filePath := c.fileService.GetFilePath(username, path)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		ctx.JSON(http.StatusNotFound, gin.H{"code": 1, "msg": "文件不存在"})
		return
	}

	// 检查是文件还是目录
	isDir, err := c.fileService.IsDirectory(username, path)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	if isDir {
		// 目录下载：打包为ZIP
		dirName := filepath.Base(path)
		if dirName == "." || dirName == "" {
			dirName = "files"
		}
		zipFileName := dirName + ".zip"

		// 设置响应头
		ctx.Header("Content-Type", "application/zip")
		ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", zipFileName))

		// 创建ZIP压缩包并直接输出到响应
		err := c.fileService.CreateZipArchive(username, path, ctx.Writer)
		if err != nil {
			// 如果已经开始写入响应，就不能再发送JSON错误了
			// 这种情况下错误会被浏览器显示为下载失败
			fmt.Printf("创建ZIP压缩包失败: %v\n", err)
			return
		}
	} else {
		// 文件下载：直接下载文件
		fileName := filepath.Base(path)
		ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
		ctx.File(filePath)
	}
}

// UploadFileWithResume 支持断点续传的文件上传
func (c *FileController) UploadFileWithResume(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	// 获取当前路径
	path := ctx.PostForm("path")

	// 获取上传的文件
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "获取上传文件失败"})
		return
	}
	defer file.Close()

	// 获取Content-Range头
	contentRange := ctx.GetHeader("Content-Range")
	if contentRange == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "缺少Content-Range头"})
		return
	}

	// 解析Content-Range头
	var start, end, total int64
	_, err = fmt.Sscanf(contentRange, "bytes %d-%d/%d", &start, &end, &total)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "Content-Range格式错误"})
		return
	}

	// 调用service层处理文件上传
	err = c.fileService.SaveFileWithResume(username, path, header.Filename, file, start, end, total)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	// 如果是最后一个分片
	if end+1 >= total {
		ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "上传完成"})
	} else {
		ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "分片上传成功", "data": gin.H{
			"nextStart": end + 1,
		}})
	}
}

// PreviewFile 预览文件
func (c *FileController) PreviewFile(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	path := ctx.Query("path")
	if path == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "文件路径不能为空"})
		return
	}

	filePath := c.fileService.GetFilePath(username, path)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		ctx.JSON(http.StatusNotFound, gin.H{"code": 1, "msg": "文件不存在"})
		return
	}

	// 获取文件类型
	ext := strings.ToLower(filepath.Ext(path))
	var contentType string
	switch ext {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".gif":
		contentType = "image/gif"
	case ".mp4":
		contentType = "video/mp4"
	case ".webm":
		contentType = "video/webm"
	case ".mp3":
		contentType = "audio/mpeg"
	case ".wav":
		contentType = "audio/wav"
	case ".pdf":
		contentType = "application/pdf"
	case ".txt", ".js", ".json", ".html", ".css", ".xml", ".md", ".log":
		contentType = "text/plain; charset=utf-8"
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "不支持的文件类型"})
		return
	}

	// 设置响应头
	ctx.Header("Content-Type", contentType)
	ctx.File(filePath)
}

// GetThumbnail 获取缩略图
func (c *FileController) GetThumbnail(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	path := ctx.Query("path")
	if path == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "文件路径不能为空"})
		return
	}

	filePath := c.fileService.GetFilePath(username, path)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		ctx.JSON(http.StatusNotFound, gin.H{"code": 1, "msg": "文件不存在"})
		return
	}

	// 检查是否为图片文件
	ext := strings.ToLower(filepath.Ext(path))
	if !isImageFile(ext) {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "不支持的图片格式"})
		return
	}

	// 获取缩略图尺寸参数
	width := 150  // 默认宽度
	height := 150 // 默认高度

	if w := ctx.Query("width"); w != "" {
		if parsedWidth, err := strconv.Atoi(w); err == nil && parsedWidth > 0 && parsedWidth <= 500 {
			width = parsedWidth
		}
	}

	if h := ctx.Query("height"); h != "" {
		if parsedHeight, err := strconv.Atoi(h); err == nil && parsedHeight > 0 && parsedHeight <= 500 {
			height = parsedHeight
		}
	}

	// 生成缩略图
	thumbnail, err := c.generateThumbnail(filePath, uint(width), uint(height))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": "生成缩略图失败: " + err.Error()})
		return
	}

	// 设置响应头
	ctx.Header("Content-Type", "image/jpeg")
	ctx.Header("Cache-Control", "public, max-age=86400") // 缓存1天

	// 输出缩略图
	if err := jpeg.Encode(ctx.Writer, thumbnail, &jpeg.Options{Quality: 85}); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": "输出缩略图失败"})
		return
	}
}

// generateThumbnail 生成缩略图
func (c *FileController) generateThumbnail(filePath string, width, height uint) (image.Image, error) {
	// 打开原图
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()

	// 解码图片
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("解码图片失败: %v", err)
	}

	// 生成缩略图
	thumbnail := resize.Thumbnail(width, height, img, resize.Lanczos3)
	return thumbnail, nil
}

// isImageFile 检查是否为图片文件
func isImageFile(ext string) bool {
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}

// GetStorageInfo 获取用户存储信息
func (c *FileController) GetStorageInfo(ctx *gin.Context) {
	username := ctx.GetString("username")
	if username == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
		return
	}

	storageInfo, err := c.fileService.GetUserStorageInfo(username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	// 添加调试信息
	fmt.Printf("用户 %s 存储信息: 已使用=%d字节(%.2fMB), 总配额=%d字节(%.2fMB)\n",
		username,
		storageInfo.Used, float64(storageInfo.Used)/(1024*1024),
		storageInfo.Total, float64(storageInfo.Total)/(1024*1024))

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": storageInfo})
}

// CheckUserQuota 检查用户配额（管理员接口）
func (c *FileController) CheckUserQuota(ctx *gin.Context) {
	username := ctx.Query("username")
	if username == "" {
		// 如果没有指定用户，返回当前用户信息
		username = ctx.GetString("username")
		if username == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "未登录"})
			return
		}
	}

	storageInfo, err := c.fileService.GetUserStorageInfo(username)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	// 格式化显示信息
	result := gin.H{
		"username":      username,
		"used_bytes":    storageInfo.Used,
		"total_bytes":   storageInfo.Total,
		"used_mb":       fmt.Sprintf("%.2f", float64(storageInfo.Used)/(1024*1024)),
		"total_mb":      fmt.Sprintf("%.2f", float64(storageInfo.Total)/(1024*1024)),
		"usage_percent": fmt.Sprintf("%.1f%%", float64(storageInfo.Used)/float64(storageInfo.Total)*100),
		"is_over_quota": storageInfo.Used > storageInfo.Total,
	}

	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": result})
}
