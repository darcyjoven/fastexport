// Package construct
// @Description
// @Author  darcy  2024/1/15 9:28
// @Update  darcy  2024/1/15 9:28
package construct

import (
	"github.com/xuri/excelize/v2"
	"log"
)

var (
	border = []excelize.Border{
		{
			Type:  "left",
			Color: "000000",
			Style: 1,
		},
		{
			Type:  "right",
			Color: "000000",
			Style: 1,
		},
		{
			Type:  "top",
			Color: "000000",
			Style: 1,
		},
		{
			Type:  "bottom",
			Color: "000000",
			Style: 1,
		},
	}
)

// Border
//
//	@Description: 仅边框
//	@param f
func Border(f *excelize.File) int {
	style, err := f.NewStyle(&excelize.Style{
		Border: border,
	})
	if err != nil {
		log.Fatal(err)
	}
	return style
}

// Number
//
//	@Description: 保留小数位数
//	@param f
//	@param size
//	@return int
func Number(f *excelize.File, size int) int {

	exp := "0."
	for i := 0; i < size; i++ {
		exp += "0"
	}

	style, err := f.NewStyle(&excelize.Style{
		Border:       border,
		CustomNumFmt: &exp,
	})
	if err != nil {
		log.Fatal(err)
	}
	return style
}

// Date
//
//	@Description: 日期样式
//	@param f
//	@return int
func Date(f *excelize.File) int {

	exp := "yyyy/mm/dd"
	style, err := f.NewStyle(&excelize.Style{
		Border:       border,
		CustomNumFmt: &exp,
	})
	if err != nil {
		log.Fatal(err)
	}
	return style
}

// DateTime
//
//	@Description: 时间格式
//	@param f
//	@return int
func DateTime(f *excelize.File) int {

	exp := "yyyy/mm/dd hh:mm:ss"
	style, err := f.NewStyle(&excelize.Style{
		Border:       border,
		CustomNumFmt: &exp,
	})
	if err != nil {
		log.Fatal(err)
	}
	return style
}

// TitleStyle
//
//	@Description: 标题
//	@param f
//	@return int
func TitleStyle(f *excelize.File) int {
	style, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{
				Type:  "left",
				Color: "000000",
				Style: 2,
			},
			{
				Type:  "right",
				Color: "000000",
				Style: 2,
			},
			{
				Type:  "top",
				Color: "000000",
				Style: 2,
			},
			{
				Type:  "bottom",
				Color: "000000",
				Style: 2,
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	return style
}
