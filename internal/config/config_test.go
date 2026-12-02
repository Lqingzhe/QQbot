package config

import (
	"path/filepath"
	"runtime"
	"testing"
)

func getProjectRoot() string {
	// 获取当前测试文件的路径
	_, filename, _, _ := runtime.Caller(0)
	// 当前文件在 config/ 下，向上跳一级到根目录
	return filepath.Dir(filepath.Dir(filepath.Dir(filename)))
}

func TestGetConfig(t *testing.T) {
	Config, err := GetConfig(getProjectRoot() + "/config.yaml")
	if err != nil {
		t.Error(err)
	}
	t.Log(Config)
}

func TestSetConfig(t *testing.T) {
	Config, err := GetConfig(getProjectRoot() + "/config.yaml")
	if err != nil {
		t.Error(err)
	}
	err = SetConfig(Config, "./test-config.yaml")
	if err != nil {
		t.Error(err)
	}
	t.Log("success")
}
