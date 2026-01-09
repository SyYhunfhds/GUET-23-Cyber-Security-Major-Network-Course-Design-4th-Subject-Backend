package startup_without_config

import (
	"backend/core"
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/creasty/defaults"
	"github.com/spf13/viper"
)

func TestSetDefaultConfigWithoutFile(t *testing.T) {
	conf := &core.Config{}

	if err := defaults.Set(conf); err != nil {
		t.Errorf("Error setting defaults: %v", err)
	}
	// fmt.Printf("%#v", conf)
}
func TestLoadConfigWithoutFile(t *testing.T) {
	conf := &core.Config{}
	if err := defaults.Set(conf); err != nil {
		t.Errorf("Error setting config: %v", err)
	}
	// fmt.Printf("%#v", conf)

	/*
		viper.SetConfigName("config")
			root := "."
			viper.AddConfigPath(root) // 项目根目录
			viper.SetConfigType("yaml")
	*/

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Error reading config file: %v", err)
		// 以防蜜汁加载异常
	}

	viper.SetDefault("log.filename", fmt.Sprintf(
		"./log/server-%v.log", time.Now().Format("2006-01-02"),
	))

	if err := viper.Unmarshal(conf); err != nil {
		t.Errorf("Error loading config: %v", err)
	}
	// fmt.Printf("%#v", conf)
}

func TestConfigDiff(t *testing.T) {
	confWithoutFile := &core.Config{}
	if err := defaults.Set(confWithoutFile); err != nil {
		t.Errorf("Error setting config: %v", err)
	}
	fmt.Printf("无配置文件: \n%#v\n", confWithoutFile)

	confWithFile := core.GetConfig()
	fmt.Printf("配置文件: \n%#v\n", confWithFile)
}
