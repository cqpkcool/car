package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// 性能测试：创建大量测试文件
func main() {
	testDir := "./test_files"

	// 清理测试目录
	if err := os.RemoveAll(testDir); err != nil {
		log.Printf("清理测试目录失败: %v", err)
	}

	// 创建测试目录
	if err := os.MkdirAll(testDir, 0755); err != nil {
		log.Fatalf("创建测试目录失败: %v", err)
	}

	fmt.Println("开始创建测试文件...")

	// 创建大量测试文件
	startTime := time.Now()
	fileCount := 1000

	for i := 0; i < fileCount; i++ {
		fileName := fmt.Sprintf("test_file_%d.txt", i)
		filePath := filepath.Join(testDir, fileName)

		content := fmt.Sprintf("这是测试文件 %d 的内容", i)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			log.Printf("创建文件 %s 失败: %v", fileName, err)
			continue
		}

		if i%100 == 0 {
			fmt.Printf("已创建 %d 个文件...\n", i)
		}
	}

	elapsed := time.Since(startTime)
	fmt.Printf("创建 %d 个测试文件完成，耗时: %v\n", fileCount, elapsed)

	// 测试目录遍历性能
	fmt.Println("\n开始测试目录遍历性能...")

	// 测试1: 直接遍历
	startTime = time.Now()
	var files []string
	err := filepath.Walk(testDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})

	if err != nil {
		log.Fatalf("遍历目录失败: %v", err)
	}

	elapsed = time.Since(startTime)
	fmt.Printf("直接遍历 %d 个文件，耗时: %v\n", len(files), elapsed)

	// 测试2: 分页遍历（模拟优化后的效果）
	fmt.Println("\n开始测试分页遍历性能...")
	pageSize := 50
	totalPages := (len(files) + pageSize - 1) / pageSize

	startTime = time.Now()
	for page := 1; page <= totalPages; page++ {
		start := (page - 1) * pageSize
		end := start + pageSize
		if end > len(files) {
			end = len(files)
		}

		// 模拟分页处理
		pageFiles := files[start:end]
		_ = pageFiles // 使用分页数据

		if page%10 == 0 {
			fmt.Printf("已处理 %d/%d 页...\n", page, totalPages)
		}
	}

	elapsed = time.Since(startTime)
	fmt.Printf("分页遍历 %d 个文件，共 %d 页，耗时: %v\n", len(files), totalPages, elapsed)

	// 测试3: 搜索性能
	fmt.Println("\n开始测试搜索性能...")
	searchKeyword := "test_file_500"

	startTime = time.Now()
	var searchResults []string
	for _, file := range files {
		if filepath.Base(file) == searchKeyword+".txt" {
			searchResults = append(searchResults, file)
		}
	}

	elapsed = time.Since(startTime)
	fmt.Printf("搜索关键词 '%s'，找到 %d 个结果，耗时: %v\n", searchKeyword, len(searchResults), elapsed)

	fmt.Println("\n性能测试完成！")
	fmt.Printf("测试目录: %s\n", testDir)
	fmt.Printf("总文件数: %d\n", len(files))
	fmt.Printf("建议: 在生产环境中使用分页加载和缓存机制来优化性能\n")
}
