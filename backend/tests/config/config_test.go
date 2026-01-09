package config

import (
	"backend/core"
	"fmt"
	"testing"
)

func TestLocateRootPath(t *testing.T) {
	dir, err := core.LocateRootDir("")
	if err != nil {
		t.Error(err)
		return
	}
	fmt.Printf("存在配置文件的可能路径为%v\n", dir)
}
