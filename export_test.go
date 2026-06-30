// Package main
// @Description
// @Author  darcy  2024/5/9 14:31
// @Update  darcy  2024/5/9 14:31
package main

import (
	"export/excel"
	"testing"
)

func Test_cimq020(t *testing.T) {
	excel.ExpExcel(
		"cimq024",
		"cimq024532230a9bd6b-f4c9-4743-918f-dd55f1608438.xml",
		[]string{
			"s_img",
		},
		[]string{
			"cimq0245322de109faa-7324-4817-b887-cdf604944218.xml",
		},
	)
}

func Test_apmq002(t *testing.T) {
	excel.ExpExcel(
		"apmq002",
		"apmq002_17094530492_record.xml",
		[]string{
			"s_pmk_1",
		},
		[]string{
			"apmq002_17094530492_value_s_pmk_1.xml",
		},
	)
}

