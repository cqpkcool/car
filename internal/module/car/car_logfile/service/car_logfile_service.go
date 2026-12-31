package service

import (
	"fmt"
	"io"
	"mbs/config"
	"mbs/internal/utils/hash"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// FileInfo 文件信息
type FileInfo struct {
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	Type         string     `json:"type"` // "file" 或 "directory"
	Size         int64      `json:"size"`
	ModifiedTime time.Time  `json:"modifiedTime"`
	Children     []FileInfo `json:"children,omitempty"`
}

// FileChecksum 文件校验和信息
type FileChecksum struct {
	MD5    string `json:"md5"`
	SHA256 string `json:"sha256"`
}

// FileListResponse 文件列表响应
type FileListResponse struct {
	Files    []FileInfo `json:"files"`
	Total    int64      `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
	HasMore  bool       `json:"hasMore"`
}

// ICarLogfileService 日志文件配置服务接口
type ICarLogfileService interface {
	GetDirectoryTree(rootPath string) ([]FileInfo, error)
	GetFileList(path string, page, pageSize int) (*FileListResponse, error)
	SearchFiles(searchPath, keyword string, page, pageSize int) (*FileListResponse, error)
	UploadFileChunk(path, fileName string, chunkIndex, totalChunks int, chunk io.Reader, chunkSize int64) error
	DeleteFile(path string) error
	CreateDirectory(path string) error
	CalculateFileChecksum(filePath string) (*FileChecksum, error)
	GetDirectoryStats(path string) (int64, int64, error) // 新增：获取目录统计信息
}

// CarLogfileService 日志文件配置服务实现
type CarLogfileService struct {
	db         *gorm.DB
	uploadPath string
	chunkSize  int
	cache      map[string]*cacheItem
	cacheMutex sync.RWMutex
}

// cacheItem 缓存项
type cacheItem struct {
	data      interface{}
	timestamp time.Time
	expires   time.Duration
}

// NewCarLogfileService 创建日志文件配置服务
func NewCarLogfileService(db *gorm.DB) ICarLogfileService {
	return &CarLogfileService{
		db:         db,
		cache:      make(map[string]*cacheItem),
		cacheMutex: sync.RWMutex{},
	}
}

// getCache 获取缓存
func (s *CarLogfileService) getCache(key string) (interface{}, bool) {
	s.cacheMutex.RLock()
	defer s.cacheMutex.RUnlock()

	if item, exists := s.cache[key]; exists {
		if time.Since(item.timestamp) < item.expires {
			return item.data, true
		}
		// 缓存过期，删除
		delete(s.cache, key)
	}
	return nil, false
}

// setCache 设置缓存
func (s *CarLogfileService) setCache(key string, data interface{}, expires time.Duration) {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	s.cache[key] = &cacheItem{
		data:      data,
		timestamp: time.Now(),
		expires:   expires,
	}
}

// clearCache 清除指定路径相关的缓存
func (s *CarLogfileService) clearCache(path string) {
	s.cacheMutex.Lock()
	defer s.cacheMutex.Unlock()

	// 获取基础路径（去掉文件名，只保留目录部分）
	basePath := filepath.Dir(path)

	// 清除所有相关的缓存键
	keysToDelete := []string{}

	for key := range s.cache {
		// 清除目录树缓存
		if strings.HasPrefix(key, "tree:") {
			keysToDelete = append(keysToDelete, key)
		}

		// 清除文件列表缓存（所有分页）
		if strings.HasPrefix(key, "list:") {
			// 检查是否是同一目录下的缓存
			if strings.HasPrefix(key, "list:"+basePath+":") {
				keysToDelete = append(keysToDelete, key)
			}
		}

		// 清除搜索缓存
		if strings.HasPrefix(key, "search:") {
			// 检查是否是同一目录下的搜索缓存
			if strings.HasPrefix(key, "search:"+basePath+":") {
				keysToDelete = append(keysToDelete, key)
			}
		}

		// 清除统计缓存
		if strings.HasPrefix(key, "stats:") {
			if strings.HasPrefix(key, "stats:"+basePath) {
				keysToDelete = append(keysToDelete, key)
			}
		}
	}

	// 删除缓存
	for _, key := range keysToDelete {
		delete(s.cache, key)
	}
}

// GetDirectoryTree 获取目录树（优化版本）
func (s *CarLogfileService) GetDirectoryTree(rootPath string) ([]FileInfo, error) {
	cacheKey := "tree:" + rootPath
	if cached, exists := s.getCache(cacheKey); exists {
		return cached.([]FileInfo), nil
	}

	// 创建一个map来存储目录节点，key为目录路径
	dirMap := make(map[string]*FileInfo)
	// 根节点列表
	var rootNodes []FileInfo

	// 限制遍历深度，避免过深的目录结构
	maxDepth := 10

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 计算当前深度
		relPath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return nil // 忽略错误，继续处理
		}

		// 限制目录深度
		if strings.Count(relPath, string(os.PathSeparator)) > maxDepth {
			return filepath.SkipDir
		}

		// 只处理目录，跳过文件
		if !info.IsDir() {
			return nil
		}

		// 跳过根目录
		if relPath == "." {
			return nil
		}

		// 创建目录信息
		fileInfo := FileInfo{
			Name:         info.Name(),
			Path:         relPath,
			Type:         "directory",
			Size:         0,
			ModifiedTime: info.ModTime(),
			Children:     make([]FileInfo, 0),
		}

		// 将目录节点存入map
		dirMap[relPath] = &fileInfo

		// 获取父目录路径
		parentPath := filepath.Dir(relPath)

		if parentPath == "." {
			// 如果是根目录下的直接子节点
			rootNodes = append(rootNodes, fileInfo)
		} else {
			// 将当前节点添加到父节点的Children中
			if parent, exists := dirMap[parentPath]; exists {
				parent.Children = append(parent.Children, fileInfo)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 处理根节点，确保目录节点的Children被正确设置
	for i := range rootNodes {
		if dir, exists := dirMap[rootNodes[i].Path]; exists {
			rootNodes[i].Children = dir.Children
		}
	}

	// 缓存结果，有效期5分钟
	s.setCache(cacheKey, rootNodes, 5*time.Minute)

	return rootNodes, nil
}

// GetFileList 获取文件列表（分页版本）
func (s *CarLogfileService) GetFileList(path string, page, pageSize int) (*FileListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50 // 默认每页50个文件
	}
	if pageSize > 200 {
		pageSize = 200 // 最大每页200个文件
	}

	cacheKey := fmt.Sprintf("list:%s:%d:%d", path, page, pageSize)
	if cached, exists := s.getCache(cacheKey); exists {
		return cached.(*FileListResponse), nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var allFiles []FileInfo
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// 获取相对路径
		relPath, err := filepath.Rel(config.GetConfig().LogFile.UploadPath, filepath.Join(path, info.Name()))
		if err != nil {
			continue
		}

		fileInfo := FileInfo{
			Name:         info.Name(),
			Path:         relPath,
			Type:         "file",
			Size:         info.Size(),
			ModifiedTime: info.ModTime(),
		}

		if info.IsDir() {
			fileInfo.Type = "directory"
			fileInfo.Size = 0
		}

		allFiles = append(allFiles, fileInfo)
	}

	// 按类型和修改时间排序：目录在前，文件按最新修改时间排序
	sort.Slice(allFiles, func(i, j int) bool {
		if allFiles[i].Type != allFiles[j].Type {
			return allFiles[i].Type == "directory"
		}
		// 文件按修改时间倒序排列（最新的在前）
		return allFiles[i].ModifiedTime.After(allFiles[j].ModifiedTime)
	})

	// 计算分页
	total := int64(len(allFiles))
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= len(allFiles) {
		start = len(allFiles)
	}
	if end > len(allFiles) {
		end = len(allFiles)
	}

	var pageFiles []FileInfo
	if start < len(allFiles) {
		pageFiles = allFiles[start:end]
	}

	response := &FileListResponse{
		Files:    pageFiles,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		HasMore:  end < len(allFiles),
	}

	// 缓存结果，有效期2分钟
	s.setCache(cacheKey, response, 2*time.Minute)

	return response, nil
}

// SearchFiles 搜索文件（分页版本）
func (s *CarLogfileService) SearchFiles(searchPath, keyword string, page, pageSize int) (*FileListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}

	cacheKey := fmt.Sprintf("search:%s:%s:%d:%d", searchPath, keyword, page, pageSize)
	if cached, exists := s.getCache(cacheKey); exists {
		return cached.(*FileListResponse), nil
	}

	var results []FileInfo

	// 获取上传根目录配置
	uploadPath := config.GetConfig().LogFile.UploadPath

	// 限制搜索深度和文件数量
	maxSearchDepth := 5
	maxSearchResults := 1000
	currentDepth := 0

	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 限制搜索深度
		relPath, err := filepath.Rel(searchPath, path)
		if err != nil {
			return nil
		}

		currentDepth = strings.Count(relPath, string(os.PathSeparator))
		if currentDepth > maxSearchDepth {
			return filepath.SkipDir
		}

		// 限制搜索结果数量
		if len(results) >= maxSearchResults {
			return filepath.SkipAll
		}

		// 检查文件名是否包含关键词
		if strings.Contains(strings.ToLower(info.Name()), strings.ToLower(keyword)) {
			// 计算相对于上传根目录的路径
			relPath, err := filepath.Rel(uploadPath, path)
			if err != nil {
				return nil
			}

			fileInfo := FileInfo{
				Name:         info.Name(),
				Path:         relPath,
				Type:         "file",
				Size:         info.Size(),
				ModifiedTime: info.ModTime(),
			}

			if info.IsDir() {
				fileInfo.Type = "directory"
				fileInfo.Size = 0
			}

			results = append(results, fileInfo)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 按类型和修改时间排序：目录在前，文件按最新修改时间排序
	sort.Slice(results, func(i, j int) bool {
		if results[i].Type != results[j].Type {
			return results[i].Type == "directory"
		}
		// 文件按修改时间倒序排列（最新的在前）
		return results[i].ModifiedTime.After(results[j].ModifiedTime)
	})

	// 计算分页
	total := int64(len(results))
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= len(results) {
		start = len(results)
	}
	if end > len(results) {
		end = len(results)
	}

	var pageResults []FileInfo
	if start < len(results) {
		pageResults = results[start:end]
	}

	response := &FileListResponse{
		Files:    pageResults,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		HasMore:  end < len(results),
	}

	// 缓存结果，有效期1分钟
	s.setCache(cacheKey, response, 1*time.Minute)

	return response, err
}

// UploadFileChunk 上传文件分片
func (s *CarLogfileService) UploadFileChunk(path, fileName string, chunkIndex, totalChunks int, chunk io.Reader, chunkSize int64) error {
	// 创建临时目录
	tempDir := filepath.Join(path, ".temp")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return err
	}

	// 临时文件路径
	tempFile := filepath.Join(tempDir, fileName+".part")

	// 打开临时文件
	file, err := os.OpenFile(tempFile, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// 定位到正确的偏移量
	if _, err := file.Seek(int64(chunkIndex)*chunkSize, 0); err != nil {
		return err
	}

	// 写入分片数据
	if _, err := io.Copy(file, chunk); err != nil {
		return err
	}

	// 如果是最后一个分片，完成上传
	if chunkIndex == totalChunks-1 {
		// 关闭临时文件
		file.Close()

		// 移动文件到最终位置
		finalPath := filepath.Join(path, fileName)
		if err := os.Rename(tempFile, finalPath); err != nil {
			return err
		}

		// 清理临时目录
		os.RemoveAll(tempDir)
	}

	return nil
}

// DeleteFile 删除文件或目录
func (s *CarLogfileService) DeleteFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	var deleteErr error
	if info.IsDir() {
		deleteErr = os.RemoveAll(path)
	} else {
		deleteErr = os.Remove(path)
	}

	// 如果删除成功，清除相关缓存
	if deleteErr == nil {
		s.clearCache(path)
	}

	return deleteErr
}

// CreateDirectory 创建目录
func (s *CarLogfileService) CreateDirectory(path string) error {
	return os.MkdirAll(path, 0755)
}

// CalculateFileChecksum 计算文件校验和
func (s *CarLogfileService) CalculateFileChecksum(filePath string) (*FileChecksum, error) {
	// 计算MD5
	md5Hash, err := hash.CalculateMD5(filePath)
	if err != nil {
		return nil, err
	}

	// 计算SHA256
	sha256Hash, err := hash.CalculateSHA256(filePath)
	if err != nil {
		return nil, err
	}

	return &FileChecksum{
		MD5:    md5Hash,
		SHA256: sha256Hash,
	}, nil
}

// GetDirectoryStats 获取目录统计信息
func (s *CarLogfileService) GetDirectoryStats(path string) (int64, int64, error) {
	cacheKey := "stats:" + path
	if cached, exists := s.getCache(cacheKey); exists {
		if stats, ok := cached.([]int64); ok && len(stats) == 2 {
			return stats[0], stats[1], nil
		}
	}

	var fileCount, totalSize int64
	maxDepth := 3 // 限制统计深度

	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续统计
		}

		// 限制统计深度
		relPath, err := filepath.Rel(path, filePath)
		if err != nil {
			return nil
		}

		if strings.Count(relPath, string(os.PathSeparator)) > maxDepth {
			return filepath.SkipDir
		}

		if !info.IsDir() {
			fileCount++
			totalSize += info.Size()
		}

		return nil
	})

	if err != nil {
		return 0, 0, err
	}

	// 缓存统计结果，有效期10分钟
	s.setCache(cacheKey, []int64{fileCount, totalSize}, 10*time.Minute)

	return fileCount, totalSize, nil
}
