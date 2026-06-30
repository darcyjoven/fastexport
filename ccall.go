// Package main
// @Description
// @Author  darcy  2024/1/9 16:58
// @Update  darcy  2024/1/9 16:58
package main

/*
char* expexcel1(char* prog,char* record,char* page1,char* value1);
char* expexcel(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3);
char* expexcel5(char* prog,char* record,char* page1,char* value1,char* page2,char* value2,char* page3,char* value3,char* page4,char* value4,char* page5,char* value5);
*/
import "C"
import "fmt"

// 模拟调用so
func export() {
	ret := C.expexcel1(C.CString("aapt110"), C.CString(""), C.CString("aapt110"), C.CString("aapt110"))
	msg := C.GoString(ret)
	fmt.Println(msg)
}

func exportexcel(prog, record, page1, value1, page2, value2, page3, value3 string) string {
	ret := C.expexcel(C.CString(prog), C.CString(record), C.CString(page1), C.CString(value1), C.CString(page2), C.CString(value2), C.CString(page3), C.CString(value3))
	msg := C.GoString(ret)
	return msg
}

func exportexcel5(prog, record, page1, value1, page2, value2, page3, value3, page4, value4, page5, value5 string) string {
	ret := C.expexcel5(C.CString(prog), C.CString(record), C.CString(page1), C.CString(value1),
		C.CString(page2), C.CString(value2), C.CString(page3), C.CString(value4),
		C.CString(page4), C.CString(value4), C.CString(page5), C.CString(value5))
	msg := C.GoString(ret)
	return msg
}
