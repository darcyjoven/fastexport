// Package excel
// @Description
// @Author  darcy  2024/1/16 15:43
// @Update  darcy  2024/1/16 15:43
package excel

import (
	"export/construct"
	"export/util"
	"regexp"
	"strconv"
	"time"

	"github.com/beevik/etree"
	"github.com/xuri/excelize/v2"
)

// getItem
//
//	@Description: 获得栏位的尺寸和数据字典
//	需要将hidden为1的排除
func getItem(element *etree.Element) (float64, map[string]string) {
	// 宽度
	width := element.SelectAttrValue("width", "10")
	w, err := strconv.ParseFloat(width, 0)
	if err != nil {
		w = 10
	}
	// 数据字典
	dictionary := make(map[string]string)
	switch element.Tag {
	case "CheckBox":
		y := element.SelectAttrValue("valueChecked", "1")
		n := element.SelectAttrValue("valueUnchecked", "0")
		dictionary[y] = "是"
		dictionary[n] = "否"
		dictionary[""] = ""
	case "ComboBox":
		items := element.FindElements("./Item")
		for _, v := range items {
			key := v.SelectAttrValue("name", "")
			value := v.SelectAttrValue("text", "")
			dictionary[key] = value
		}
	case "RadioGroup":
		// 	TODO
	}
	return w, dictionary
}

// title2Cell
//
//	@Description: 标题字段转为Cell
//	@param f
//	@param titles
//	@return []excelize.Cell
func title2Cell(f *excelize.File, titles []construct.Title) []interface{} {
	cells := make([]interface{}, len(titles))
	for i := 0; i < len(titles); i++ {
		cells[i] = excelize.Cell{
			StyleID: construct.TitleStyle(f),
			Value:   titles[i].Name,
		}
	}
	return cells
}

// data2Cell
//
//	@Description: data转为Cell
//	@param f
//	@return []any
func data2Cell(f *excelize.File, fields []construct.ValueField, titles []construct.Title) []interface{} {
	cells := make([]interface{}, len(titles))
	for i := 0; i < len(titles); i++ {
		for j := 0; j < len(fields); j++ {
			if fields[j].Name == titles[i].Column {
				// 时间翻倍
				v := fields[j].Value
				typ := fields[j].Type
				if len(titles[i].Item) != 0 {
					v = titles[i].Item[v]
					typ = "VARCHAR"
				}
				// 值需要转化为对应类型
				s1, v1 := getStyle(f, typ, v)
				cells[i] = excelize.Cell{
					StyleID: s1,
					Value:   v1,
				}
				break
			}
		}
	}
	return cells
}

// getStyle
//
//	@Description: 根据字段类型得到不同样式
//	@param f
//	@param Type
//	@return int
func getStyle(f *excelize.File, Type string, v string) (int, interface{}) {
	// 整数
	validNum := regexp.MustCompile(`BIGINT|FLOAT|INTEGER|MONEY|SMALLFLOAT|SMALLINT`)
	if validNum.MatchString(Type) {
		v1, err := strconv.Atoi(v)
		if err != nil {
			v1 = 0
		}
		return construct.Number(f, 0), v1
	}
	// decimal
	decimal := regexp.MustCompile(`DECIMAL.*`)
	if decimal.MatchString(Type) {
		_, scale := util.GetDecimal(Type)
		v1, err := strconv.ParseFloat(v, scale)
		if err != nil {
			v1 = 0
		}
		return construct.Number(f, scale), v1
	}
	// date
	if Type == "DATE" {
		v1 := parseDate(v)
		return construct.Date(f), v1
	}
	// datetime
	if Type == "DATETIME" {
		v1 := parseDate(v)
		return construct.DateTime(f), v1
	}
	// 只有边框
	return construct.Border(f), v
}

// parseDate
//
//	@Description: 字符串转为日期
//	@param v
//	@return time.Time
func parseDate(v string) (t time.Time) {
	t, err := time.Parse("06/01/02", v)
	if err != nil {
		t, err = time.Parse("2006/01/02", v)
		if err != nil {
			return time.Time{}
		}
	}
	return
}
