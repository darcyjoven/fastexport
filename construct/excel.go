// Package construct
// @Description
// @Author  darcy  2024/1/15 8:35
// @Update  darcy  2024/1/15 8:35
package construct

import (
	"github.com/beevik/etree"
	"github.com/xuri/excelize/v2"
)

// Sheet
//
//	@Description: 工作簿
type Sheet struct {
	//	Page 代码
	Page string
	// 解析后的Value
	Value  *Value
	Record *etree.Element
	// 标题
	Title []Title
	//	Data 资料
	Data [][]excelize.Cell
}

// Title
//
//	@Description: 标题
type Title struct {
	//	Column 栏位编码
	Column string
	//	Name 说明
	Name string
	//	Size 宽度
	Size float64
	//	Hide 是否隐藏
	Hidde bool
	//	Order 排序
	Order int
	//	Type 数据类型
	Type string
	//	Item combobox等类型的字段
	Item map[string]string
}

// Value 文件结构体
type Value struct {
	// XMLName xml.Name `xml:"Array"`
	// Text    string   `xml:",chardata"`
	Length int           `xml:"length,attr"`
	Record []ValueRecord `xml:"Record"`
}
type ValueField struct {
	// Text  string `xml:",chardata"`
	Type  string `xml:"type,attr"`
	Value string `xml:"value,attr"`
	Name  string `xml:"name,attr"`
}

type ValueRecord struct {
	// Text  string `xml:",chardata"`
	Field []ValueField `xml:"Field"`
}
