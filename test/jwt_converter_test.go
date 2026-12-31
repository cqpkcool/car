package main

import (
	"fmt"
	"mbs/internal/utils/convert"
)

func main() {
	// 创建JWT claims转换器
	converter := convert.NewJWTClaimsConverter()

	// 测试不同类型的值转换为uint
	testCases := []interface{}{
		float64(123),
		int(456),
		int64(789),
		uint(101112),
		uint64(131415),
		"161718",
	}

	fmt.Println("=== JWT Claims 类型转换测试 ===")

	for i, testCase := range testCases {
		result, err := converter.ToUint(testCase)
		if err != nil {
			fmt.Printf("测试用例 %d (%T): %v - 错误: %v\n", i+1, testCase, testCase, err)
		} else {
			fmt.Printf("测试用例 %d (%T): %v -> uint: %d\n", i+1, testCase, testCase, result)
		}
	}

	// 测试错误情况
	fmt.Println("\n=== 错误情况测试 ===")
	errorCases := []interface{}{
		nil,
		"invalid",
		float64(-1),
		"",
	}

	for i, testCase := range errorCases {
		result, err := converter.ToUint(testCase)
		if err != nil {
			fmt.Printf("错误测试 %d (%T): %v - 预期错误: %v\n", i+1, testCase, testCase, err)
		} else {
			fmt.Printf("错误测试 %d (%T): %v -> 意外成功: %d\n", i+1, testCase, testCase, result)
		}
	}

	// 测试字符串转换
	fmt.Println("\n=== 字符串转换测试 ===")
	stringCases := []interface{}{
		"hello",
		int(123),
		float64(456.789),
		uint(789),
	}

	for i, testCase := range stringCases {
		result, err := converter.ToString(testCase)
		if err != nil {
			fmt.Printf("字符串测试 %d (%T): %v - 错误: %v\n", i+1, testCase, testCase, err)
		} else {
			fmt.Printf("字符串测试 %d (%T): %v -> string: %s\n", i+1, testCase, testCase, result)
		}
	}

	fmt.Println("\n=== 测试完成 ===")
}
