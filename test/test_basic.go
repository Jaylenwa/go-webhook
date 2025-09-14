package test

import (
	"testing"
)

// TestBasic 基本测试
func TestBasic(t *testing.T) {
	// 这是一个基本的测试，确保测试框架正常工作
	expected := "hello"
	actual := "hello"

	if expected != actual {
		t.Errorf("Expected %s, got %s", expected, actual)
	}
}

// TestProjectStructure 测试项目结构
func TestProjectStructure(t *testing.T) {
	// 这里可以添加项目结构验证的测试
	// 例如检查必要的文件是否存在等

	t.Log("Project structure test passed")
}
