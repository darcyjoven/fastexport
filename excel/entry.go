// Package excel
// @Description
// @Author  darcy  2024/1/12 15:45
// @Update  darcy  2024/1/12 15:45
package excel

import (
	"export/construct"
	"export/util"
	"fmt"
	"log"
	"strconv"

	"github.com/beevik/etree"
	"github.com/xuri/excelize/v2"
)

// ExpExcel 导出excel
func ExpExcel(prog, record string, page, value []string) string {
	file := util.GenFileName(prog)
	f := excelize.NewFile()

	// 	处理record
	a := etree.NewDocument()
	err := a.ReadFromFile(record)
	if err != nil {
		log.Fatal(err)
	}
	e := &Excel{
		File:   f,
		Record: a,
	}

	e.Sheet = make(map[string]construct.Sheet)
	for i := 0; i < len(page); i++ {
		if page[i] == "" || value[i] == "" {
			continue
		}
		err := e.NewSheet(page[i], value[i])
		if err != nil {
			log.Fatal(err)
		}
	}
	// 保存文件
	defer func(f *excelize.File, name string, opts ...excelize.Options) {
		err := f.SaveAs(name)
		if err != nil {
			log.Println(err)
		}
		err = f.Close()
		if err != nil {
			log.Println(err)
		}
	}(f, file)
	return file
}

// Excel
//
//	@Description: excel
type Excel struct {
	File   *excelize.File
	Sheet  map[string]construct.Sheet
	Record *etree.Document
	Del    bool
}

// NewSheet
//
//	@Description: 新建Sheet
//	@receiver e
//	@return err
func (e *Excel) NewSheet(page, value string) (err error) {
	// 获得Value
	sheet := construct.Sheet{
		Page:  page,
		Value: util.CvtValue(value),
	}
	// 获得page对应的name
	// 1.1 get sheet name
	name := ""
	name, sheet.Record = e.sheetName(page)
	e.Sheet[name] = sheet
	// 1.2 delete Sheet1
	_, err = e.File.NewSheet(name)
	if err != nil {
		return err
	}
	_, ok := e.Sheet["Sheet1"]
	if ok {
		return err
	}
	if !e.Del {
		err := e.File.DeleteSheet("Sheet1")
		if err != nil {
			log.Fatalf(err.Error())
		}
		e.Del = true
	}

	// 2. add title & set column size
	stream, err := e.setTitle(name)
	if err != nil {
		return err
	}
	// 3. add data
	return e.setData(name, stream)
}

// sheetName
//
//	@Description: 得到page对应的name
//	@receiver e
//	@param page
//	@return string
func (e *Excel) sheetName(page string) (string, *etree.Element) {

	tables := e.Record.FindElements(".//Table")
	for _, table := range tables {
		if table == nil {
			continue
		}
		tag1 := table.SelectAttrValue("name", "")
		tag2 := table.SelectAttrValue("tabName", "")
		if tag1 == page || tag2 == page {
			par := table.Parent()
			if par.Tag == "Page" {
				return par.SelectAttrValue("text", page), table
			} else {
				return page, table
			}
		}
	}
	log.Fatalf("未找到page %s 对应的资料", page)
	return "", nil
}

// setTitle
//
//	@Description: 获得，并设置标题
//	@receiver e
//	@param page
//	@return err
func (e *Excel) setTitle(page string) (stream *excelize.StreamWriter, err error) {
	// 2.1 get column name,size,hide,order,data type
	cols := e.Sheet[page].Record.FindElements(".//TableColumn")

	if len(cols) == 0 {
		return nil, fmt.Errorf("%s没找到任何一个字段", page)
	}
	// append(e.Sheet[page].Title, )
	sheet, ok := e.Sheet[page]
	if !ok {
		log.Fatalf("找不到page资料 %s", page)
	}

	for _, v := range cols {
		// 获取栏位必要信息
		temp := construct.Title{}
		hidden := v.SelectAttrValue("hidden", "0")
		temp.Hidde = hidden == "1" || hidden == "2"
		if temp.Hidde {
			continue
		}
		temp.Column = v.SelectAttrValue("colName", "")
		temp.Name = v.SelectAttrValue("text", temp.Column)
		order := v.SelectAttrValue("tabIndex", "0")
		temp.Order, err = strconv.Atoi(order)
		if err != nil {
			return nil, err
		}
		temp.Type = v.SelectAttrValue("sqlType", "CHAR")
		item := v.FindElement("./*[1]")
		temp.Size, temp.Item = getItem(item)
		sheet.Title = append(sheet.Title, temp)
	}
	// 2.2 set width
	stream, err = e.File.NewStreamWriter(page)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(sheet.Title); i++ {
		err := stream.SetColWidth(i+1, i+2, sheet.Title[i].Size)
		if err != nil {
			return nil, err
		}
	}
	// 2.2.1
	// 设置首行冻结
	err = stream.SetPanes(&excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
		Selection: []excelize.Selection{
			{SQRef: "A2:XFD2", ActiveCell: "A2", Pane: "bottomLeft"},
		},
	})
	if err != nil {
		return nil, err
	}
	// 2.3 set title
	err = stream.SetRow("A1", title2Cell(e.File, sheet.Title))
	if err != nil {
		return nil, err
	}
	e.Sheet[page] = sheet
	return stream, err
}

// setData
//
//	@Description: 填入数据
//	@receiver e
//	@param page
//	@param stream
//	@return err
func (e *Excel) setData(page string, stream *excelize.StreamWriter) (err error) {
	// 每行资料
	for i := 0; i < e.Sheet[page].Value.Length; i++ {
		// 3.1 convert data to excelize.Cell by title
		cells := data2Cell(e.File, e.Sheet[page].Value.Record[i].Field, e.Sheet[page].Title)
		// 3.2 add data
		err = stream.SetRow("A"+strconv.Itoa(i+2), cells)
		if err != nil {
			return err
		}
	}
	return stream.Flush()
}
