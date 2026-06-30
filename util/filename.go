// Package util
// @Description
// @Author  darcy  2024/1/12 15:48
// @Update  darcy  2024/1/12 15:48
package util

import (
	"github.com/teris-io/shortid"
	"os"
	"path/filepath"
)

// GenFileName
//
//	@Description: 构造文件名称
//	@return string
func GenFileName(prog string) string {
	id, _ := shortid.Generate()
	tempDir := os.Getenv("TEMPDIR")
	if tempDir != "" {
		return filepath.Join(tempDir, prog+"-"+id+".xlsx")
	}
	return prog + "-" + id + ".xlsx"
}
