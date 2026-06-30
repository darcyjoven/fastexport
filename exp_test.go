// Package export
// @Description
// @Author  darcy  2024/1/9 16:49
// @Update  darcy  2024/1/9 16:49
package main

import "testing"

// 测试参数是否正确
func Test_Param(t *testing.T) {
	export()
}

// 双档多页签
// 每个页签是一个page
func Test_Excel_p_admin_wo(t *testing.T) {
	exportexcel("p_admin_wo",
		"./temp/p_admin_wo61854c6119d2-efb2-4de9-965d-729b374c30b0.xml",
		"s_sfb",
		"./temp/p_admin_wo61852491a64f-7c6b-4346-8aee-ffd18e965c3e.xml",
		"s_sfa",
		"./temp/p_admin_wo61859826ce7d-c090-4bb0-ab03-60a84317a1c1.xml",
		"s_sgm",
		"./temp/p_admin_wo618528867f69-5f51-4009-9f25-022a44e9e1ac.xml",
	)
}

// 多页面，并归属于不同的folder
func Test_Excel_apmq002(t *testing.T) {
	exportexcel("apmq002",
		"./temp/apmq002186881ba8534e-92eb-4d3a-9ebd-b173d364e363.xml",
		"s_pmk",
		"./temp/apmq00218688f57ade6c-32a9-438e-a11a-1ef756794923.xml",
		"s_pmk_1",
		"./temp/apmq002186888ea37768-c60e-40ef-be74-419b7c7459e0.xml",
		"",
		"",
	)
}

// 双档单页签
func Test_Excel_aapt330(t *testing.T) {
	exportexcel("aapt330",
		"./temp/aapt3306673d6629360-d83c-413a-9182-4c2fb4f0fc34.xml",
		"s_apg",
		"./temp/aapt330667343bce4d4-0883-48d3-9901-5fa811b03bf4.xml",
		"s_aph",
		"./temp/aapt33066733526aece-7783-4348-b413-39b0187faee5.xml",
		"",
		"",
	)
}

// 单档仅table
func Test_Excel_aooi030(t *testing.T) {
	exportexcel("aooi040",
		"./temp/aooi0408991a71bcfbd-2fec-47e4-856b-5c06a668f539.xml",
		"s_gen",
		"./temp/aooi040899185f21e28-75da-42e8-a942-71b38c398514.xml",
		"",
		"",
		"",
		"",
	)
}

func Test_Excel_NoPage(t *testing.T) {
	exportexcel("cimi997",
		"./temp/cimi9971427f85121ff-e4c5-4bd0-9d3c-9ae61f84f44e.xml",
		"s_close",
		"./temp/cimi99731793b6591094-bc4e-41ca-8a25-55ebb3d6dae9.xml",
		"",
		"",
		"",
		"",
	)
}

func TestAxmt400(t *testing.T) {
	exportexcel("cxmq002",
		"cxmq0022067164bfdf02-27fb-4480-b997-98e3cb020ebe.xml", "s_cxm",
		"cxmq002206719dad6931-21b7-416d-b893-2359c7edb105.xml",
		"", "", "", "")
}

func Test_Excel_cimq023(t *testing.T) {
	exportexcel5("cimq023",
		"./temp/cimq023289175fc443e8-01df-44c8-aede-40950bf069cf.xml",
		"s_oga",
		"./temp/cimq0232891723423317-55f6-4839-89cd-272c4953ed61.xml",
		"s_sfb",
		"./temp/cimq023289175c82f893-7236-4903-beb4-75d6de4bc311.xml",
		"s_sfu",
		"./temp/cimq023289175cf9263a-79fe-4c3d-9220-2e7dabda8eed.xml",
		"s_total",
		"./temp/cimq023289176ce4db95-8c07-41d9-a120-29c11a72c125.xml",
		"", "",
	)
}

func Test_Excel_cimq024(t *testing.T) {
	exportexcel5("cimq024",
		"./cimq024245612eac0b79-5ac5-4f97-8598-e29edc614012.xml",
		"s_img", "./cimq02424561fe8d53e2-6641-4fc8-b98a-4ff364add8b1.xml",
		"s_product", "./cimq024478460b3a7e1-979a-48f5-82ca-cc700ee0c35f.xml",
		"s_materials", "./cimq024245613485ec8c-4813-4b95-ac53-9ccdfb31de4c.xml",
		"s_fpc", "./cimq02424561bbfb06b5-f0b7-4c2a-854f-17b1c33991b3.xml",
		"s_device", "./cimq02424561c65ed342-7c2b-4027-b355-d146100c7ace.xml",
	)
}
