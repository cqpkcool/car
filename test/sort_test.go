package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// FileInfo 文件信息结构
type FileInfo struct {
	Name         string
	Path         string
	Type         string
	Size         int64
	ModifiedTime time.Time
}

// 测试文件排序功能
func main() {
	testDir := "./test_sort_files"

	// 清理测试目录
	if err := os.RemoveAll(testDir); err != nil {
		log.Printf("清理测试目录失败: %v", err)
	}

	// 创建测试目录
	if err := os.MkdirAll(testDir, 0755); err != nil {
		log.Fatalf("创建测试目录失败: %v", err)
	}

	fmt.Println("开始创建测试文件...")

	// 创建测试文件，每个文件有不同的修改时间
	fileCount := 10
	var files []FileInfo

	for i := 0; i < fileCount; i++ {
		fileName := fmt.Sprintf("test_file_%d.txt", i)
		filePath := filepath.Join(testDir, fileName)

		content := fmt.Sprintf("这是测试文件 %d 的内容", i)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			log.Printf("创建文件 %s 失败: %v", fileName, err)
			continue
		}

		// 设置不同的修改时间，让文件1最旧，文件10最新
		modTime := time.Now().Add(-time.Duration(fileCount-i) * time.Hour)
		if err := os.Chtimes(filePath, modTime, modTime); err != nil {
			log.Printf("设置文件时间失败: %v", err)
		}

		// 获取文件信息
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			log.Printf("获取文件信息失败: %v", err)
			continue
		}

		files = append(files, FileInfo{
			Name:         fileName,
			Path:         filePath,
			Type:         "file",
			Size:         fileInfo.Size(),
			ModifiedTime: fileInfo.ModTime(),
		})

		fmt.Printf("创建文件: %s, 修改时间: %v\n", fileName, modTime.Format("2006-01-02 15:04:05"))
	}

	// 创建一些目录
	dirNames := []string{"old_dir", "new_dir"}
	for i, dirName := range dirNames {
		dirPath := filepath.Join(testDir, dirName)
		if err := os.Mkdir(dirPath, 0755); err != nil {
			log.Printf("创建目录失败: %v", err)
			continue
		}

		// 设置目录时间
		dirTime := time.Now().Add(-time.Duration(i+1) * 24 * time.Hour)
		if err := os.Chtimes(dirPath, dirTime, dirTime); err != nil {
			log.Printf("设置目录时间失败: %v", err)
		}

		dirInfo, err := os.Stat(dirPath)
		if err != nil {
			log.Printf("获取目录信息失败: %v", err)
			continue
		}

		files = append(files, FileInfo{
			Name:         dirName,
			Path:         dirPath,
			Type:         "directory",
			Size:         0,
			ModifiedTime: dirInfo.ModTime(),
		})

		fmt.Printf("创建目录: %s, 修改时间: %v\n", dirName, dirTime.Format("2006-01-02 15:04:05"))
	}

	fmt.Println("\n排序前的文件列表:")
	for i, file := range files {
		fmt.Printf("%d. %s (%s) - %v\n", i+1, file.Name, file.Type, file.ModifiedTime.Format("2006-01-02 15:04:05"))
	}

	// 应用排序规则：目录在前，文件按修改时间倒序
	sort.Slice(files, func(i, j int) bool {
		if files[i].Type != files[j].Type {
			return files[i].Type == "directory"
		}
		// 文件按修改时间倒序排列（最新的在前）
		return files[i].ModifiedTime.After(files[j].ModifiedTime)
	})

	fmt.Println("\n排序后的文件列表:")
	for i, file := range files {
		fmt.Printf("%d. %s (%s) - %v\n", i+1, file.Name, file.Type, file.ModifiedTime.Format("2006-01-02 15:04:05"))
	}

	// 验证排序结果
	fmt.Println("\n排序验证:")

	// 检查目录是否在前面
	dirCount := 0
	for _, file := range files {
		if file.Type == "directory" {
			dirCount++
		} else {
			break
		}
	}
	fmt.Printf("目录数量: %d, 目录是否都在前面: %v\n", dirCount, dirCount == 2)

	// 检查文件是否按时间倒序
	fileCount = 0
	var lastFileTime time.Time
	for _, file := range files {
		if file.Type == "file" {
			if fileCount == 0 {
				lastFileTime = file.ModifiedTime
			} else {
				if file.ModifiedTime.After(lastFileTime) {
					fmt.Printf("排序错误: %s (%v) 应该排在 %s (%v) 后面\n",
						file.Name, file.ModifiedTime.Format("2006-01-02 15:04:05"),
						files[fileCount-1].Name, lastFileTime.Format("2006-01-02 15:04:05"))
				}
				lastFileTime = file.ModifiedTime
			}
			fileCount++
		}
	}

	fmt.Printf("文件数量: %d, 排序验证完成\n", fileCount)

	// 测试分页功能
	fmt.Println("\n测试分页功能:")
	pageSize := 3
	totalPages := (len(files) + pageSize - 1) / pageSize

	for page := 1; page <= totalPages; page++ {
		start := (page - 1) * pageSize
		end := start + pageSize
		if end > len(files) {
			end = len(files)
		}

		fmt.Printf("\n第 %d 页 (显示 %d-%d 项):\n", page, start+1, end)
		for i := start; i < end; i++ {
			file := files[i]
			fmt.Printf("  %d. %s (%s) - %v\n", i+1, file.Name, file.Type, file.ModifiedTime.Format("2006-01-02 15:04:05"))
		}
	}

	fmt.Println("\n排序测试完成！")
	fmt.Printf("测试目录: %s\n", testDir)
	fmt.Printf("总项目数: %d\n", len(files))
	fmt.Printf("排序规则: 目录在前，文件按修改时间倒序（最新的在前）\n")
}
