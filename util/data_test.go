package util

import "testing"

func Test_CvtXml(t *testing.T) {
	v := CvtValue("D:\\code\\extend\\go\\code\\export\\temp\\p_admin_wo61852491a64f-7c6b-4346-8aee-ffd18e965c3e.xml")
	if len(v.Record) == 0 {
		t.Error("want record got nil")
	}
}
