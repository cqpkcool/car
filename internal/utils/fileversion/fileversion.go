package fileversion

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// FileProperties 文件属性结构体
type FileProperties struct {
	Description      string `json:"description"`       // 说明/文件描述
	FileType         string `json:"file_type"`         // 类型
	FileVersion      string `json:"file_version"`      // 文件版本
	ProductName      string `json:"product_name"`      // 产品名称
	ProductVersion   string `json:"product_version"`   // 产品版本
	Copyright        string `json:"copyright"`         // 版权
	Size             string `json:"size"`              // 大小
	ModifyTime       string `json:"modify_time"`       // 修改日期
	Language         string `json:"language"`          // 语言
	CompanyName      string `json:"company_name"`      // 公司名称
	InternalName     string `json:"internal_name"`     // 内部名称
	LegalTrademarks  string `json:"legal_trademarks"`  // 法律商标
	OriginalFilename string `json:"original_filename"` // 原始文件名
}

// GetExeVersion 获取EXE文件的版本信息
func GetExeVersion(filePath string) (string, error) {
	// 打开文件
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 解析PE文件
	peFile, err := pe.NewFile(file)
	if err != nil {
		return "", err
	}
	defer peFile.Close()

	// 查找版本资源
	var versionInfo string
	var versionInfoErr error

	// 获取版本资源
	versionInfo, versionInfoErr = extractVersionFromResources(peFile)
	if versionInfoErr == nil && versionInfo != "" {
		return versionInfo, nil
	}

	return "未知版本", errors.New("无法获取版本信息")
}

// GetExeProperties 获取EXE文件的详细属性信息
func GetExeProperties(filePath string) (*FileProperties, error) {
	properties := &FileProperties{}

	// 获取文件基本信息
	if err := getFileBasicInfo(filePath, properties); err != nil {
		return nil, fmt.Errorf("获取文件基本信息失败: %v", err)
	}

	// 尝试获取PE文件的版本资源信息
	if err := getPEVersionInfo(filePath, properties); err != nil {
		// 如果获取PE信息失败，至少返回基本信息
		// 不返回错误，因为基本信息已经获取成功
	}

	return properties, nil
}

// getFileBasicInfo 获取文件基本信息
func getFileBasicInfo(filePath string, properties *FileProperties) error {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return err
	}

	// 文件大小
	size := fileInfo.Size()
	if size >= 1024*1024 {
		properties.Size = fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	} else if size >= 1024 {
		properties.Size = fmt.Sprintf("%.1f KB", float64(size)/1024)
	} else {
		properties.Size = fmt.Sprintf("%d B", size)
	}

	// 修改时间
	properties.ModifyTime = fileInfo.ModTime().Format("2006/1/2 15:04")

	// 文件类型（基于扩展名）
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".exe":
		properties.FileType = "应用程序"
	case ".dll":
		properties.FileType = "动态链接库"
	case ".sys":
		properties.FileType = "系统文件"
	default:
		properties.FileType = "应用程序"
	}

	return nil
}

// getPEVersionInfo 获取PE文件的版本信息
func getPEVersionInfo(filePath string, properties *FileProperties) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	peFile, err := pe.NewFile(file)
	if err != nil {
		return err
	}
	defer peFile.Close()

	// 获取资源段
	resourceSection := peFile.Section(".rsrc")
	if resourceSection == nil {
		return errors.New("未找到资源段")
	}

	resourceData, err := resourceSection.Data()
	if err != nil {
		return err
	}

	// 解析版本信息
	versionInfo, err := parseVersionInfo(resourceData)
	if err != nil {
		return err
	}

	// 填充属性信息
	properties.FileVersion = versionInfo["FileVersion"]
	properties.ProductVersion = versionInfo["ProductVersion"]
	properties.Description = versionInfo["FileDescription"]
	properties.ProductName = versionInfo["ProductName"]
	properties.Copyright = versionInfo["LegalCopyright"]
	properties.CompanyName = versionInfo["CompanyName"]
	properties.InternalName = versionInfo["InternalName"]
	properties.LegalTrademarks = versionInfo["LegalTrademarks"]
	properties.OriginalFilename = versionInfo["OriginalFilename"]

	// 语言信息
	if lang, exists := versionInfo["Language"]; exists {
		properties.Language = lang
	} else {
		properties.Language = "中文(简体, 中国)"
	}

	return nil
}

// parseVersionInfo 解析版本信息资源
func parseVersionInfo(resourceData []byte) (map[string]string, error) {
	versionInfo := make(map[string]string)

	// 首先尝试查找StringFileInfo
	stringFileInfoPattern := []byte("StringFileInfo")
	stringFileInfoIndex := bytes.Index(resourceData, stringFileInfoPattern)

	if stringFileInfoIndex != -1 {
		// 找到StringFileInfo，尝试解析字符串信息
		versionStrings := map[string]string{
			"FileDescription":  "FileDescription",
			"FileVersion":      "FileVersion",
			"ProductName":      "ProductName",
			"ProductVersion":   "ProductVersion",
			"LegalCopyright":   "LegalCopyright",
			"CompanyName":      "CompanyName",
			"InternalName":     "InternalName",
			"LegalTrademarks":  "LegalTrademarks",
			"OriginalFilename": "OriginalFilename",
		}

		for key, pattern := range versionStrings {
			// 尝试UTF-16搜索
			if value := searchStringInResource(resourceData, pattern, true); value != "" {
				versionInfo[key] = value
			} else if value := searchStringInResource(resourceData, pattern, false); value != "" {
				// 如果UTF-16搜索失败，尝试ASCII搜索
				versionInfo[key] = value
			}
		}
	}

	// 无论是否找到StringFileInfo，都尝试从VS_FIXEDFILEINFO获取版本号
	if versionInfo["FileVersion"] == "" {
		if version, err := extractVersionFromFixedFileInfo(resourceData); err == nil {
			versionInfo["FileVersion"] = version
		}
	}

	// 如果ProductVersion也为空，使用FileVersion
	if versionInfo["ProductVersion"] == "" && versionInfo["FileVersion"] != "" {
		versionInfo["ProductVersion"] = versionInfo["FileVersion"]
	}

	// 尝试更宽松的字符串搜索方式
	if len(versionInfo) == 0 || (versionInfo["FileDescription"] == "" && versionInfo["ProductName"] == "") {
		// 使用更宽松的方式搜索版本信息
		if moreInfo := extractVersionInfoFlexible(resourceData); len(moreInfo) > 0 {
			for k, v := range moreInfo {
				if versionInfo[k] == "" {
					versionInfo[k] = v
				}
			}
		}
	}

	// 如果还是没有找到任何有用信息，返回一个包含基本版本号的map
	if len(versionInfo) == 0 {
		// 最后尝试从固定文件信息结构获取版本
		if version, err := extractVersionFromFixedFileInfo(resourceData); err == nil {
			versionInfo["FileVersion"] = version
			versionInfo["ProductVersion"] = version
		}
	}

	return versionInfo, nil
}

// extractVersionInfoFlexible 使用更灵活的方式提取版本信息
func extractVersionInfoFlexible(resourceData []byte) map[string]string {
	result := make(map[string]string)

	// 定义要搜索的字段及其可能的变体
	searchPatterns := map[string][]string{
		"FileDescription": {"FileDescription", "File Description"},
		"ProductName":     {"ProductName", "Product Name"},
		"CompanyName":     {"CompanyName", "Company Name"},
		"LegalCopyright":  {"LegalCopyright", "Legal Copyright", "Copyright"},
	}

	for field, patterns := range searchPatterns {
		for _, pattern := range patterns {
			// 尝试ASCII搜索
			if value := searchStringInResource(resourceData, pattern, false); value != "" {
				result[field] = value
				break
			}
			// 尝试UTF-16搜索
			if value := searchStringInResource(resourceData, pattern, true); value != "" {
				result[field] = value
				break
			}
		}
	}

	return result
}

// searchStringInResource 在资源中搜索字符串
func searchStringInResource(resourceData []byte, pattern string, isUTF16 bool) string {
	var searchBytes []byte

	if isUTF16 {
		// 转换为UTF-16LE
		keyUTF16 := utf16.Encode([]rune(pattern))
		searchBytes = make([]byte, len(keyUTF16)*2)
		for i, r := range keyUTF16 {
			binary.LittleEndian.PutUint16(searchBytes[i*2:], r)
		}
	} else {
		// 使用ASCII
		searchBytes = []byte(pattern)
	}

	index := bytes.Index(resourceData, searchBytes)
	if index == -1 {
		return ""
	}

	// 查找等号或冒号后的值
	valueStart := index + len(searchBytes)

	// 跳过可能的分隔符
	for valueStart < len(resourceData) &&
		(resourceData[valueStart] == 0 || resourceData[valueStart] == '=' ||
			resourceData[valueStart] == ':' || resourceData[valueStart] == ' ') {
		valueStart++
	}

	if valueStart >= len(resourceData) {
		return ""
	}

	// 查找值的结束位置
	valueEnd := valueStart
	if isUTF16 {
		// UTF-16模式，查找双零终止符
		for valueEnd < len(resourceData)-1 {
			if resourceData[valueEnd] == 0 && resourceData[valueEnd+1] == 0 {
				break
			}
			valueEnd += 2
		}

		if (valueEnd-valueStart)%2 != 0 {
			valueEnd--
		}

		if valueEnd > valueStart {
			valueBytes := resourceData[valueStart:valueEnd]
			uint16Slice := make([]uint16, len(valueBytes)/2)
			for i := 0; i < len(valueBytes); i += 2 {
				uint16Slice[i/2] = binary.LittleEndian.Uint16(valueBytes[i:])
			}
			runes := utf16.Decode(uint16Slice)
			result := string(runes)
			// 清理结果中的空字符
			result = strings.TrimRight(result, "\x00")
			return strings.TrimSpace(result)
		}
	} else {
		// ASCII模式，查找单零终止符或不可打印字符
		for valueEnd < len(resourceData) {
			if resourceData[valueEnd] == 0 || resourceData[valueEnd] < 32 || resourceData[valueEnd] > 126 {
				break
			}
			valueEnd++
		}

		if valueEnd > valueStart {
			return strings.TrimSpace(string(resourceData[valueStart:valueEnd]))
		}
	}

	return ""
}

// extractVersionFromFixedFileInfo 从VS_FIXEDFILEINFO结构中提取版本信息（改进版）
func extractVersionFromFixedFileInfo(resourceData []byte) (string, error) {
	// 查找VS_VERSION_INFO签名
	vsVersionInfoSignature := []byte{0x56, 0x00, 0x53, 0x00, 0x5F, 0x00, 0x56, 0x00, 0x45, 0x00, 0x52, 0x00, 0x53, 0x00, 0x49, 0x00, 0x4F, 0x00, 0x4E, 0x00, 0x5F, 0x00, 0x49, 0x00, 0x4E, 0x00, 0x46, 0x00, 0x4F, 0x00}
	index := bytes.Index(resourceData, vsVersionInfoSignature)
	if index == -1 {
		// 尝试查找简化的版本信息签名
		simpleSignature := []byte("VS_VERSION_INFO")
		index = bytes.Index(resourceData, simpleSignature)
		if index == -1 {
			return "", errors.New("未找到版本信息结构")
		}
	}

	// 查找VS_FIXEDFILEINFO结构的签名 (0xFEEF04BD)
	fixedFileInfoSignature := []byte{0xBD, 0x04, 0xEF, 0xFE}

	// 在版本信息附近搜索VS_FIXEDFILEINFO
	searchStart := index
	searchEnd := index + 200 // 在合理范围内搜索
	if searchEnd > len(resourceData) {
		searchEnd = len(resourceData)
	}

	fixedInfoIndex := bytes.Index(resourceData[searchStart:searchEnd], fixedFileInfoSignature)
	if fixedInfoIndex == -1 {
		return "", errors.New("未找到VS_FIXEDFILEINFO结构")
	}

	// 调整为绝对位置
	fixedInfoIndex += searchStart

	// VS_FIXEDFILEINFO结构中版本信息的偏移
	// dwFileVersionMS 在偏移 8
	// dwFileVersionLS 在偏移 12
	versionOffset := fixedInfoIndex + 8
	if versionOffset+8 > len(resourceData) {
		return "", errors.New("版本数据不足")
	}

	// 读取文件版本信息
	fileVersionMS := binary.LittleEndian.Uint32(resourceData[versionOffset : versionOffset+4])
	fileVersionLS := binary.LittleEndian.Uint32(resourceData[versionOffset+4 : versionOffset+8])

	// 提取版本号的四个部分
	major := (fileVersionMS >> 16) & 0xFFFF
	minor := fileVersionMS & 0xFFFF
	build := (fileVersionLS >> 16) & 0xFFFF
	revision := fileVersionLS & 0xFFFF

	return fmt.Sprintf("%d.%d.%d.%d", major, minor, build, revision), nil
}

// extractVersionFromResources 从PE资源中提取版本信息
func extractVersionFromResources(peFile *pe.File) (string, error) {
	// 获取资源目录
	resourceSection := peFile.Section(".rsrc")
	if resourceSection == nil {
		return "", errors.New("未找到资源段")
	}

	// 读取资源段数据
	resourceData, err := resourceSection.Data()
	if err != nil {
		return "", err
	}

	// 查找VS_VERSION_INFO结构
	vsVersionInfoSignature := []byte{0x56, 0x00, 0x53, 0x00, 0x5F, 0x00, 0x56, 0x00, 0x45, 0x00, 0x52, 0x00, 0x53, 0x00, 0x49, 0x00, 0x4F, 0x00, 0x4E, 0x00, 0x5F, 0x00, 0x49, 0x00, 0x4E, 0x00, 0x46, 0x00, 0x4F, 0x00}
	index := bytes.Index(resourceData, vsVersionInfoSignature)
	if index == -1 {
		return "", errors.New("未找到版本信息结构")
	}

	// 尝试查找FileVersion字符串
	fileVersionSignature := []byte{0x46, 0x00, 0x69, 0x00, 0x6C, 0x00, 0x65, 0x00, 0x56, 0x00, 0x65, 0x00, 0x72, 0x00, 0x73, 0x00, 0x69, 0x00, 0x6F, 0x00, 0x6E, 0x00}
	fileVersionIndex := bytes.Index(resourceData, fileVersionSignature)
	if fileVersionIndex == -1 {
		return "", errors.New("未找到文件版本信息")
	}

	// 尝试解析VS_FIXEDFILEINFO结构
	// VS_FIXEDFILEINFO通常在VS_VERSION_INFO后的固定偏移处
	vsFixedFileInfoOffset := index + len(vsVersionInfoSignature) + 10 // 跳过签名和一些固定字段
	if vsFixedFileInfoOffset+8 > len(resourceData) {
		return "", errors.New("资源数据不足")
	}

	// 尝试从VS_FIXEDFILEINFO中提取版本信息
	// 版本信息通常存储在VS_FIXEDFILEINFO的dwFileVersionMS和dwFileVersionLS字段中
	// 这些字段的偏移通常是固定的，但可能因PE文件格式的变化而有所不同
	// 这里我们尝试一个常见的偏移
	versionOffset := vsFixedFileInfoOffset + 8 // 跳过dwSignature和dwStrucVersion
	if versionOffset+16 > len(resourceData) {
		return "", errors.New("资源数据不足")
	}

	// 读取版本号的四个部分
	var versionParts [4]uint16
	for i := 0; i < 4; i++ {
		if versionOffset+2 > len(resourceData) {
			return "", errors.New("资源数据不足")
		}
		versionParts[i] = binary.LittleEndian.Uint16(resourceData[versionOffset : versionOffset+2])
		versionOffset += 2
	}

	// 格式化版本号
	version := fmt.Sprintf("%d.%d.%d.%d", versionParts[1], versionParts[0], versionParts[3], versionParts[2])
	return version, nil
}

// ReadResourceData 读取资源数据
func ReadResourceData(r io.ReaderAt, offset, size uint32) ([]byte, error) {
	data := make([]byte, size)
	_, err := r.ReadAt(data, int64(offset))
	return data, err
}

// GetFileVersionFast 快速获取文件版本信息 (跨平台支持 Windows/Linux)
// 仅获取版本号，不获取其他详细属性信息，性能更优
func GetFileVersionFast(filePath string) (string, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("文件不存在: %s", filePath)
	}

	// 根据文件扩展名和系统判断处理方式
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".exe", ".dll", ".sys":
		// Windows PE文件，使用PE解析
		return getWindowsPEVersionFast(filePath)
	case ".so":
		// Linux共享库，尝试从ELF头获取版本信息
		return getLinuxELFVersionFast(filePath)
	case ".deb":
		// Debian包，解析控制文件
		return getDebianVersionFast(filePath)
	case ".rpm":
		// RPM包，解析RPM头
		return getRPMVersionFast(filePath)
	case ".AppImage":
		// AppImage应用，尝试从内嵌信息获取
		return getAppImageVersionFast(filePath)
	default:
		// 其他文件类型，尝试通用方法
		return getGenericVersionFast(filePath)
	}
}

// getWindowsPEVersionFast Windows PE文件版本快速获取
func getWindowsPEVersionFast(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 解析PE文件
	peFile, err := pe.NewFile(file)
	if err != nil {
		return "", fmt.Errorf("不是有效的PE文件: %v", err)
	}
	defer peFile.Close()

	// 获取资源段
	resourceSection := peFile.Section(".rsrc")
	if resourceSection == nil {
		return "", errors.New("未找到资源段")
	}

	resourceData, err := resourceSection.Data()
	if err != nil {
		return "", err
	}

	// 优先尝试从VS_FIXEDFILEINFO获取版本（最快方法）
	if version, err := extractVersionFromFixedFileInfo(resourceData); err == nil && version != "" && version != "0.0.0.0" {
		return version, nil
	}

	// 如果固定文件信息获取失败，尝试字符串资源方式
	versionInfo, err := parseVersionInfoFast(resourceData)
	if err != nil {
		return "", err
	}

	if fileVersion, exists := versionInfo["FileVersion"]; exists && fileVersion != "" {
		return fileVersion, nil
	}

	if productVersion, exists := versionInfo["ProductVersion"]; exists && productVersion != "" {
		return productVersion, nil
	}

	return "", errors.New("未找到版本信息")
}

// parseVersionInfoFast 快速解析版本信息（仅获取版本号）
func parseVersionInfoFast(resourceData []byte) (map[string]string, error) {
	versionInfo := make(map[string]string)

	// 只搜索版本相关的字段，提高性能
	versionFields := []string{"FileVersion", "ProductVersion"}

	for _, field := range versionFields {
		// 优先尝试UTF-16搜索
		if value := searchStringInResource(resourceData, field, true); value != "" {
			versionInfo[field] = value
			break // 找到一个版本就返回，提高性能
		}
		// 尝试ASCII搜索
		if value := searchStringInResource(resourceData, field, false); value != "" {
			versionInfo[field] = value
			break
		}
	}

	return versionInfo, nil
}

// getLinuxELFVersionFast Linux ELF文件版本快速获取
func getLinuxELFVersionFast(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 读取ELF头
	var elfHeader [64]byte
	_, err = file.Read(elfHeader[:])
	if err != nil {
		return "", err
	}

	// 检查ELF魔数
	if string(elfHeader[0:4]) != "\x7fELF" {
		return "", errors.New("不是有效的ELF文件")
	}

	// 尝试从文件名推断版本信息
	if version := extractVersionFromFilename(filepath.Base(filePath)); version != "" {
		return version, nil
	}

	// 尝试从符号表或字符串表中查找版本信息
	return searchVersionInELF(file)
}

// searchVersionInELF 在ELF文件中搜索版本信息
func searchVersionInELF(file *os.File) (string, error) {
	// 读取整个文件内容用于字符串搜索
	file.Seek(0, 0)
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	// 搜索常见的版本字符串模式
	versionPatterns := []string{
		"version ", "Version ", "VERSION ",
		"v", "V",
		"[0-9]+\\.[0-9]+",
		"[0-9]+\\.[0-9]+\\.[0-9]+",
		"[0-9]+\\.[0-9]+\\.[0-9]+\\.[0-9]+",
	}

	content := string(data)

	// 使用正则表达式搜索版本模式
	for _, pattern := range versionPatterns {
		if strings.Contains(pattern, "\\") {
			// 正则表达式模式
			if version := searchVersionByRegex(content, pattern); version != "" {
				return version, nil
			}
		} else {
			// 简单字符串搜索
			if version := searchVersionByString(content, pattern); version != "" {
				return version, nil
			}
		}
	}

	return "", errors.New("未找到版本信息")
}

// getDebianVersionFast Debian包版本快速获取
func getDebianVersionFast(filePath string) (string, error) {
	// 对于.deb文件，版本信息通常在文件名中
	filename := filepath.Base(filePath)
	if version := extractVersionFromFilename(filename); version != "" {
		return version, nil
	}

	// TODO: 可以扩展为解析deb包的控制文件
	return "", errors.New("暂不支持解析deb包内部版本信息")
}

// getRPMVersionFast RPM包版本快速获取
func getRPMVersionFast(filePath string) (string, error) {
	// 对于.rpm文件，版本信息通常在文件名中
	filename := filepath.Base(filePath)
	if version := extractVersionFromFilename(filename); version != "" {
		return version, nil
	}

	// TODO: 可以扩展为解析RPM头
	return "", errors.New("暂不支持解析RPM包内部版本信息")
}

// getAppImageVersionFast AppImage版本快速获取
func getAppImageVersionFast(filePath string) (string, error) {
	// AppImage版本信息可能在文件名中
	filename := filepath.Base(filePath)
	if version := extractVersionFromFilename(filename); version != "" {
		return version, nil
	}

	// TODO: 可以扩展为解析AppImage内部的.desktop文件
	return "", errors.New("暂不支持解析AppImage内部版本信息")
}

// getGenericVersionFast 通用文件版本获取
func getGenericVersionFast(filePath string) (string, error) {
	// 尝试从文件名提取版本信息
	filename := filepath.Base(filePath)
	if version := extractVersionFromFilename(filename); version != "" {
		return version, nil
	}

	// 对于文本文件，尝试读取内容搜索版本信息
	if isTextFile(filePath) {
		return searchVersionInTextFile(filePath)
	}

	return "", errors.New("无法从该文件类型获取版本信息")
}

// extractVersionFromFilename 从文件名提取版本信息
func extractVersionFromFilename(filename string) string {
	// 移除文件扩展名
	name := strings.TrimSuffix(filename, filepath.Ext(filename))

	// 常见版本号模式
	patterns := []string{
		`(\d+\.\d+\.\d+\.\d+)`,     // x.x.x.x
		`(\d+\.\d+\.\d+)`,          // x.x.x
		`(\d+\.\d+)`,               // x.x
		`[vV](\d+\.\d+\.\d+\.\d+)`, // v|V + x.x.x.x
		`[vV](\d+\.\d+\.\d+)`,      // v|V + x.x.x
		`[vV](\d+\.\d+)`,           // v|V + x.x
		`-(\d+\.\d+\.\d+\.\d+)`,    // -x.x.x.x
		`-(\d+\.\d+\.\d+)`,         // -x.x.x
		`-(\d+\.\d+)`,              // -x.x
		`_(\d+\.\d+\.\d+\.\d+)`,    // _x.x.x.x
		`_(\d+\.\d+\.\d+)`,         // _x.x.x
		`_(\d+\.\d+)`,              // _x.x
	}

	for _, pattern := range patterns {
		if version := searchVersionByRegex(name, pattern); version != "" {
			return version
		}
	}

	return ""
}

// searchVersionByRegex 使用正则表达式搜索版本
func searchVersionByRegex(content, pattern string) string {
	// 简单的版本号模式匹配，不依赖正则表达式包以提高性能
	// 这里实现基本的版本号识别逻辑

	// 查找数字.数字的模式
	for i := 0; i < len(content)-2; i++ {
		if isDigit(content[i]) {
			// 找到数字，查找完整的版本号
			version := extractVersionFromPosition(content, i)
			if version != "" && isValidVersion(version) {
				return version
			}
		}
	}

	return ""
}

// searchVersionByString 使用字符串搜索版本
func searchVersionByString(content, prefix string) string {
	index := strings.Index(strings.ToLower(content), strings.ToLower(prefix))
	if index == -1 {
		return ""
	}

	// 从找到的位置开始搜索版本号
	start := index + len(prefix)
	if start >= len(content) {
		return ""
	}

	return extractVersionFromPosition(content, start)
}

// extractVersionFromPosition 从指定位置提取版本号
func extractVersionFromPosition(content string, start int) string {
	var version strings.Builder
	inVersion := false

	for i := start; i < len(content); i++ {
		char := content[i]

		if isDigit(char) {
			version.WriteByte(char)
			inVersion = true
		} else if char == '.' && inVersion && version.Len() > 0 {
			version.WriteByte(char)
		} else if inVersion && version.Len() > 0 {
			// 版本号结束
			break
		} else if !inVersion && (char == ' ' || char == '\t') {
			// 跳过前导空格
			continue
		} else if !inVersion {
			// 无效字符，跳过这个位置
			break
		}
	}

	result := version.String()
	if isValidVersion(result) {
		return result
	}

	return ""
}

// isDigit 检查字符是否为数字
func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

// isValidVersion 检查是否为有效的版本号
func isValidVersion(version string) bool {
	if version == "" {
		return false
	}

	// 至少应该包含一个点和数字
	hasDigit := false
	hasDot := false

	for _, char := range version {
		if char >= '0' && char <= '9' {
			hasDigit = true
		} else if char == '.' {
			hasDot = true
		}
	}

	// 简单验证：至少有数字，对于版本号建议包含点号分隔符
	return hasDigit && hasDot && len(version) >= 3 // 最短版本号如 "1.0"
}

// isTextFile 检查是否为文本文件
func isTextFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	textExts := []string{".txt", ".md", ".json", ".xml", ".ini", ".conf", ".cfg", ".log"}

	for _, textExt := range textExts {
		if ext == textExt {
			return true
		}
	}

	return false
}

// searchVersionInTextFile 在文本文件中搜索版本信息
func searchVersionInTextFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 只读取文件的前4KB内容以提高性能
	buffer := make([]byte, 4096)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}

	content := string(buffer[:n])

	// 搜索版本信息
	versionPrefixes := []string{"version", "Version", "VERSION", "ver", "Ver", "VER", "v", "V"}

	for _, prefix := range versionPrefixes {
		if version := searchVersionByString(content, prefix); version != "" {
			return version, nil
		}
	}

	return "", errors.New("在文本文件中未找到版本信息")
}
