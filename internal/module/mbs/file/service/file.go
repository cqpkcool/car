package service

import (
	"archive/zip"
	"fmt"
	"io"
	"mbs/internal/database"
	"mbs/internal/module/system/user/model"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"
)

type FileService struct {
	uploadPath string
	db         *gorm.DB
}

func NewFileService() *FileService {
	return &FileService{
		uploadPath: "./uploads", // 从配置文件中读取
		db:         database.GetDB(),
	}
}

type FileInfo struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	Size     int64       `json:"size"`
	IsDir    bool        `json:"isDir"`
	Children []*FileInfo `json:"children,omitempty"`
}

// ProgramDirectory 节目目录结构（简化版，用于下拉选择）
type ProgramDirectory struct {
	Name string `json:"name"` // 目录名称
	Path string `json:"path"` // 目录路径
}

// GetFileListByPath 根据路径获取文件列表
func (s *FileService) GetFileListByPath(username string, path string) ([]*FileInfo, error) {
	// 构建完整路径
	fullPath := s.GetUserDir(username)
	if path != "" {
		fullPath = filepath.Join(fullPath, path)
	}

	// 确保路径在用户目录下
	if !strings.HasPrefix(fullPath, s.GetUserDir(username)) {
		return nil, fmt.Errorf("无权访问此目录")
	}

	// 确保目录存在
	if err := os.MkdirAll(fullPath, 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %v", err)
	}

	// 读取目录内容
	files, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %v", err)
	}

	// 构建文件列表
	fileList := make([]*FileInfo, 0)
	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			continue
		}

		relativePath := filepath.Join(path, file.Name())
		fileInfo := &FileInfo{
			Name:  file.Name(),
			Path:  relativePath,
			Size:  info.Size(),
			IsDir: file.IsDir(),
		}

		// 如果是目录，递归获取子目录内容
		if file.IsDir() {
			children, err := s.GetFileListByPath(username, relativePath)
			if err != nil {
				continue
			}
			fileInfo.Children = children
		}

		fileList = append(fileList, fileInfo)
	}

	return fileList, nil
}

// GetUserDir 获取用户目录
func (s *FileService) GetUserDir(username string) string {
	return filepath.Join(s.uploadPath, username)
}

// GetUserFiles 获取用户文件列表
func (s *FileService) GetUserFiles(username string) ([]*FileInfo, error) {
	userDir := s.GetUserDir(username)

	// 检查目录是否存在
	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		return make([]*FileInfo, 0), nil
	}

	return s.getFileList(username, userDir)
}

// getFileList 递归获取目录下的所有文件
func (s *FileService) getFileList(username string, dirPath string) ([]*FileInfo, error) {
	userDir := s.GetUserDir(username)
	files, err := os.ReadDir(dirPath)
	if err != nil {
		return make([]*FileInfo, 0), err
	}

	fileList := make([]*FileInfo, 0)
	for _, file := range files {
		info, err := file.Info()
		if err != nil {
			continue
		}

		// 计算相对路径
		relPath, err := filepath.Rel(userDir, filepath.Join(dirPath, file.Name()))
		if err != nil {
			continue
		}

		fileInfo := &FileInfo{
			Name:  file.Name(),
			Path:  relPath,
			Size:  info.Size(),
			IsDir: file.IsDir(),
		}

		if file.IsDir() {
			children, err := s.getFileList(username, filepath.Join(dirPath, file.Name()))
			if err != nil {
				continue
			}
			fileInfo.Children = children
		}

		fileList = append(fileList, fileInfo)
	}

	return fileList, nil
}

// SaveFile 保存上传的文件
// func (s *FileService) SaveFile(username string, path string, file *multipart.FileHeader) error {
// 	// 构建用户目录路径
// 	userDir := s.GetUserDir(username)
// 	if path != "" {
// 		userDir = filepath.Join(userDir, path)
// 	}

// 	// 确保用户目录存在
// 	if err := os.MkdirAll(userDir, 0755); err != nil {
// 		return fmt.Errorf("创建用户目录失败: %v", err)
// 	}

// 	// 构建目标文件路径
// 	dst := filepath.Join(userDir, file.Filename)

// 	// 确保目标路径在用户目录下
// 	if !strings.HasPrefix(dst, s.GetUserDir(username)) {
// 		return fmt.Errorf("无权在此上传文件")
// 	}

// 	// 打开源文件
// 	src, err := file.Open()
// 	if err != nil {
// 		return fmt.Errorf("打开上传文件失败: %v", err)
// 	}
// 	defer src.Close()

// 	// 创建目标文件
// 	dstFile, err := os.Create(dst)
// 	if err != nil {
// 		return fmt.Errorf("创建目标文件失败: %v", err)
// 	}
// 	defer dstFile.Close()

// 	// 复制文件内容
// 	_, err = io.Copy(dstFile, src)
// 	if err != nil {
// 		return fmt.Errorf("保存文件失败: %v", err)
// 	}

// 	return nil
// }

// DeleteFile 删除文件
func (s *FileService) DeleteFile(username string, filename string) error {
	filePath := filepath.Join(s.GetUserDir(username), filename)

	// 确保只能删除用户自己的文件
	if !strings.HasPrefix(filePath, s.GetUserDir(username)) {
		return fmt.Errorf("无权访问此文件")
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("删除文件失败: %v", err)
	}

	return nil
}

// GetFilePath 获取文件完整路径
func (s *FileService) GetFilePath(username string, filename string) string {
	return filepath.Join(s.GetUserDir(username), filename)
}

// CreateDir 创建目录
func (s *FileService) CreateDir(username string, dirName string) error {
	dirPath := filepath.Join(s.GetUserDir(username), dirName)

	// 确保只能在用户自己的目录下创建
	if !strings.HasPrefix(dirPath, s.GetUserDir(username)) {
		return fmt.Errorf("无权在此创建目录")
	}

	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	return nil
}

// DeleteDir 删除目录
func (s *FileService) DeleteDir(username string, dirPath string) error {
	fullPath := filepath.Join(s.GetUserDir(username), dirPath)

	// 确保只能删除用户自己的目录
	if !strings.HasPrefix(fullPath, s.GetUserDir(username)) {
		return fmt.Errorf("无权删除此目录")
	}

	// 检查是否为目录
	info, err := os.Stat(fullPath)
	if err != nil {
		return fmt.Errorf("目录不存在: %v", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("不是目录")
	}

	if err := os.RemoveAll(fullPath); err != nil {
		return fmt.Errorf("删除目录失败: %v", err)
	}

	return nil
}

// MoveFile 移动文件或目录
func (s *FileService) MoveFile(username string, oldPath, newPath string) error {
	oldFullPath := filepath.Join(s.GetUserDir(username), oldPath)
	newFullPath := filepath.Join(s.GetUserDir(username), newPath, filepath.Base(oldPath))

	// 确保源路径和目标路径都在用户目录下
	userDir := s.GetUserDir(username)
	if !strings.HasPrefix(oldFullPath, userDir) || !strings.HasPrefix(newFullPath, userDir) {
		return fmt.Errorf("无权访问此路径")
	}

	// 检查源文件是否存在
	fileInfo, err := os.Stat(oldFullPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("源文件不存在")
	}

	// 确保目标目录存在
	if err := os.MkdirAll(filepath.Dir(newFullPath), 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %v", err)
	}

	// 如果是目录，使用复制目录的方式
	if fileInfo.IsDir() {
		if err := copyDir(oldFullPath, newFullPath); err != nil {
			return fmt.Errorf("复制目录失败: %v", err)
		}
		// 删除原目录
		if err := os.RemoveAll(oldFullPath); err != nil {
			return fmt.Errorf("删除原目录失败: %v", err)
		}
	} else {
		// 如果是文件，使用复制文件的方式
		if err := copyFile(oldFullPath, newFullPath); err != nil {
			return fmt.Errorf("复制文件失败: %v", err)
		}
		// 删除原文件
		if err := os.Remove(oldFullPath); err != nil {
			return fmt.Errorf("删除原文件失败: %v", err)
		}
	}

	return nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	// 复制文件权限
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.Chmod(dst, sourceInfo.Mode())
}

// copyDir 复制目录
func copyDir(src, dst string) error {
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	// 创建目标目录
	if err := os.MkdirAll(dst, sourceInfo.Mode()); err != nil {
		return err
	}

	directory, err := os.Open(src)
	if err != nil {
		return err
	}
	defer directory.Close()

	objects, err := directory.Readdir(-1)
	if err != nil {
		return err
	}

	for _, obj := range objects {
		srcFile := filepath.Join(src, obj.Name())
		dstFile := filepath.Join(dst, obj.Name())

		if obj.IsDir() {
			// 递归复制子目录
			if err = copyDir(srcFile, dstFile); err != nil {
				return err
			}
		} else {
			// 复制文件
			if err = copyFile(srcFile, dstFile); err != nil {
				return err
			}
		}
	}

	return nil
}

// GetUserDirs 获取用户目录列表
func (s *FileService) GetUserDirs(username string) ([]*FileInfo, error) {
	return s.getUserDirsWithPath(username, "")
}

// getUserDirsWithPath 根据路径获取用户目录列表
func (s *FileService) getUserDirsWithPath(username string, path string) ([]*FileInfo, error) {
	// 构建完整路径
	fullPath := s.GetUserDir(username)
	if path != "" {
		fullPath = filepath.Join(fullPath, path)
	}

	// 检查目录是否存在
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return make([]*FileInfo, 0), nil
	}

	// 读取目录内容
	files, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, fmt.Errorf("读取目录失败: %v", err)
	}

	// 构建目录列表
	dirList := make([]*FileInfo, 0)
	for _, file := range files {
		// 只处理目录
		if !file.IsDir() {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		relativePath := filepath.Join(path, file.Name())
		fileInfo := &FileInfo{
			Name:  file.Name(),
			Path:  relativePath,
			Size:  info.Size(),
			IsDir: true,
		}

		// 递归获取子目录
		children, err := s.getUserDirsWithPath(username, relativePath)
		if err != nil {
			continue
		}
		fileInfo.Children = children

		dirList = append(dirList, fileInfo)
	}

	return dirList, nil
}

// SaveFileWithResume 支持断点续传的文件保存
func (s *FileService) SaveFileWithResume(username string, path string, filename string, src io.Reader, start, end, total int64) error {
	// 如果是第一个分片，检查磁盘配额
	if start == 0 {
		if err := s.CheckStorageQuota(username, total); err != nil {
			return err
		}
	}

	// 构建用户目录路径
	userDir := s.GetUserDir(username)
	if path != "" {
		userDir = filepath.Join(userDir, path)
	}

	// 确保用户目录存在
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return fmt.Errorf("创建用户目录失败: %v", err)
	}

	// 构建目标文件路径
	dst := filepath.Join(userDir, filename)

	// 确保目标路径在用户目录下
	if !strings.HasPrefix(dst, s.GetUserDir(username)) {
		return fmt.Errorf("无权在此上传文件")
	}

	// 以追加模式打开文件
	var flag int
	if start == 0 {
		flag = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	} else {
		flag = os.O_CREATE | os.O_WRONLY
	}

	dstFile, err := os.OpenFile(dst, flag, 0644)
	if err != nil {
		return fmt.Errorf("打开目标文件失败: %v", err)
	}
	defer dstFile.Close()

	// 如果不是从头开始，先定位到指定位置
	if start > 0 {
		if _, err := dstFile.Seek(start, io.SeekStart); err != nil {
			return fmt.Errorf("定位文件位置失败: %v", err)
		}
	}

	// 计算需要读取的字节数
	bytesToRead := end - start + 1

	// 复制指定大小的数据
	written, err := io.CopyN(dstFile, src, bytesToRead)
	if err != nil && err != io.EOF {
		return fmt.Errorf("写入文件失败: %v", err)
	}

	if written != bytesToRead {
		return fmt.Errorf("写入的字节数不正确，期望 %d，实际 %d", bytesToRead, written)
	}

	return nil
}

// UserStorageInfo 用户存储信息
type UserStorageInfo struct {
	Used  int64 `json:"used"`  // 已使用空间(字节)
	Total int64 `json:"total"` // 总配额(字节)
}

// GetUserStorageInfo 获取用户存储信息
func (s *FileService) GetUserStorageInfo(username string) (*UserStorageInfo, error) {
	// 获取用户信息
	var user model.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, fmt.Errorf("获取用户信息失败: %v", err)
	}

	// 计算已使用空间
	used, err := s.calculateUserStorageUsed(username)
	if err != nil {
		return nil, fmt.Errorf("计算存储使用量失败: %v", err)
	}

	return &UserStorageInfo{
		Used:  used,
		Total: user.DiskQuota,
	}, nil
}

// calculateUserStorageUsed 计算用户存储使用量
func (s *FileService) calculateUserStorageUsed(username string) (int64, error) {
	userDir := s.GetUserDir(username)

	// 检查目录是否存在
	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		return 0, nil
	}

	var totalSize int64
	err := filepath.Walk(userDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			totalSize += info.Size()
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	return totalSize, nil
}

// CheckStorageQuota 检查存储配额
func (s *FileService) CheckStorageQuota(username string, additionalSize int64) error {
	storageInfo, err := s.GetUserStorageInfo(username)
	if err != nil {
		return err
	}

	if storageInfo.Used+additionalSize > storageInfo.Total {
		return fmt.Errorf("存储空间不足，当前已使用 %s，配额 %s，需要额外 %s",
			s.formatFileSize(storageInfo.Used),
			s.formatFileSize(storageInfo.Total),
			s.formatFileSize(additionalSize))
	}

	return nil
}

// formatFileSize 格式化文件大小
func (s *FileService) formatFileSize(bytes int64) string {
	if bytes <= 0 {
		return "0B"
	}

	const unit = 1024
	units := []string{"B", "K", "M", "G", "T"}

	size := float64(bytes)
	unitIndex := 0

	for size >= unit && unitIndex < len(units)-1 {
		size /= unit
		unitIndex++
	}

	// 根据大小决定小数位数
	if size >= 100 {
		return fmt.Sprintf("%.0f%s", size, units[unitIndex])
	} else if size >= 10 {
		return fmt.Sprintf("%.1f%s", size, units[unitIndex])
	} else {
		return fmt.Sprintf("%.2f%s", size, units[unitIndex])
	}
}

// CreateZipArchive 创建目录的ZIP压缩包
func (s *FileService) CreateZipArchive(username string, dirPath string, writer io.Writer) error {
	// 获取完整的目录路径
	fullDirPath := s.GetFilePath(username, dirPath)

	// 检查目录是否存在
	if _, err := os.Stat(fullDirPath); os.IsNotExist(err) {
		return fmt.Errorf("目录不存在")
	}

	// 检查是否为目录
	if info, err := os.Stat(fullDirPath); err != nil || !info.IsDir() {
		return fmt.Errorf("指定路径不是目录")
	}

	// 确保目录路径在用户目录下
	userDir := s.GetUserDir(username)
	if !strings.HasPrefix(fullDirPath, userDir) {
		return fmt.Errorf("无权访问此目录")
	}

	// 创建ZIP写入器
	zipWriter := zip.NewWriter(writer)
	defer zipWriter.Close()

	// 获取目录名作为ZIP包内的根目录
	dirName := filepath.Base(dirPath)
	if dirName == "." || dirName == "" {
		dirName = "files"
	}

	// 递归添加目录内容到ZIP包
	err := filepath.Walk(fullDirPath, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过根目录本身
		if filePath == fullDirPath {
			return nil
		}

		// 计算ZIP包内的相对路径
		relPath, err := filepath.Rel(fullDirPath, filePath)
		if err != nil {
			return err
		}

		// 构建ZIP包内的完整路径（以目录名开头）
		zipPath := filepath.Join(dirName, relPath)
		// 将路径分隔符统一为正斜杠（ZIP标准）
		zipPath = filepath.ToSlash(zipPath)

		if info.IsDir() {
			// 创建目录条目（以/结尾）
			_, err := zipWriter.Create(zipPath + "/")
			return err
		} else {
			// 创建文件条目
			zipFile, err := zipWriter.Create(zipPath)
			if err != nil {
				return err
			}

			// 打开源文件
			srcFile, err := os.Open(filePath)
			if err != nil {
				return err
			}
			defer srcFile.Close()

			// 复制文件内容
			_, err = io.Copy(zipFile, srcFile)
			return err
		}
	})

	return err
}

// IsDirectory 检查指定路径是否为目录
func (s *FileService) IsDirectory(username string, path string) (bool, error) {
	fullPath := s.GetFilePath(username, path)

	// 确保路径在用户目录下
	userDir := s.GetUserDir(username)
	if !strings.HasPrefix(fullPath, userDir) {
		return false, fmt.Errorf("无权访问此路径")
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, fmt.Errorf("路径不存在")
		}
		return false, err
	}

	return info.IsDir(), nil
}

// GetProgramDirectories 获取节目专用目录列表（简化版，用于下拉选择）
func (s *FileService) GetProgramDirectories(username string) ([]*ProgramDirectory, error) {
	userDir := s.GetUserDir(username)

	// 检查用户目录是否存在
	if _, err := os.Stat(userDir); os.IsNotExist(err) {
		// 如果用户目录不存在，返回空列表
		return make([]*ProgramDirectory, 0), nil
	}

	// 递归收集所有目录
	directories := make([]*ProgramDirectory, 0)

	// 添加根目录
	directories = append(directories, &ProgramDirectory{
		Name: "根目录",
		Path: "",
	})

	// 递归遍历用户目录
	err := s.collectDirectories(userDir, userDir, "", &directories)
	if err != nil {
		return nil, fmt.Errorf("收集目录失败: %v", err)
	}

	return directories, nil
}

// collectDirectories 递归收集目录
func (s *FileService) collectDirectories(basePath, currentPath, relativePath string, directories *[]*ProgramDirectory) error {
	files, err := os.ReadDir(currentPath)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			// 计算相对路径
			var dirRelativePath string
			if relativePath == "" {
				dirRelativePath = file.Name()
			} else {
				dirRelativePath = filepath.Join(relativePath, file.Name())
			}

			// 添加目录到列表
			*directories = append(*directories, &ProgramDirectory{
				Name: dirRelativePath, // 使用完整的相对路径作为显示名称
				Path: dirRelativePath,
			})

			// 递归处理子目录
			subDirPath := filepath.Join(currentPath, file.Name())
			err := s.collectDirectories(basePath, subDirPath, dirRelativePath, directories)
			if err != nil {
				// 如果子目录访问失败，跳过但不中断整个过程
				continue
			}
		}
	}

	return nil
}
