package render

import (
	"os"
	"testing"
)

// TestParseTemplates 预解析全部页面模板：模板引用了不存在的字段/函数时会在解析期报错，
// 此测试把这类问题拦在编译后、启动前（渲染期字段缺失只会变成 500，不易察觉）。
func TestParseTemplates(t *testing.T) {
	fsys := os.DirFS("../..")
	New(fsys, "test-hm-id", "codeva-test")
}
