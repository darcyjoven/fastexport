// Package util
// @Description
// @Author  darcy  2024/1/15 14:26
// @Update  darcy  2024/1/15 14:26
package util

import (
	"encoding/xml"
	"export/construct"
	"os"
	"regexp"
	"strconv"
)

// CvtValue
//
//	@Description: 将文件转为Value，可能会很慢
//	@return *construct.Value
func CvtValue(file string) *construct.Value {
	f, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	v := construct.Value{}
	err = xml.Unmarshal(f, &v)
	if err != nil {
		return nil
	}
	return &v
}

// GetDecimal
//
//	@Description: 获取DECIMAL的长度
//	@param input
//	@return int
//	@return int
func GetDecimal(input string) (int, int) {

	// 定义正则表达式
	re := regexp.MustCompile(`DECIMAL\((\d+),(\d+)\)`)

	// 使用正则表达式提取数字
	match := re.FindStringSubmatch(input)
	if len(match) == 3 {
		// 将提取的字符串转为数字
		num1, err1 := strconv.Atoi(match[1])
		num2, err2 := strconv.Atoi(match[2])

		// 检查转换是否成功
		if err1 == nil && err2 == nil {
			return num1, num2
		}
	}
	// 处理错误或匹配失败的情况
	return 0, 0
}
