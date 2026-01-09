package core

import (
	"fmt"
	log2 "log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/creasty/defaults"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

type server struct {
	Root string // 根目录路径
	Addr string `mapstructure:"addr" default:"localhost:8080"`
}
type log struct {
	Level    string `mapstructure:"level" default:"INFO"`
	Filename string
}
type API struct {
	BaseURL   string `yaml:"base_url" mapstructure:"base_url" default:"https://api.siliconflow.cn/v1"`
	APIKey    string `yaml:"api_key" mapstructure:"api_key" default:""`
	ModelName string `yaml:"model" mapstructure:"model" default:"zai-org/GLM-4.6"`
}
type SiliconFlow struct {
}

type APIConfig struct {
	API
	SiliconFlow
}

// 告警设置

// CPU类设置
type CPUUsage struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"75"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"90"`
}

// CPUAlarm CPU 告警设置
type CPUAlarm struct {
	CPUUsage `yaml:"usage" mapstructure:"usage"`
}

// 内存类设置

type MemoryUsage struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"80"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"90"`
}

// MemoryAlarm 内存 告警设置
type MemoryAlarm struct {
	MemoryUsage `yaml:"usage" mapstructure:"usage"`
}

// 网络流量类设置
// NetworkFlow 流量阈值
type NetworkFlow struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"70"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"85"`
}

// PacketLoss 丢包率
type PacketLoss struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"0.1"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"10"`
}

// NetworkAlarm 网络 告警设置
type NetworkAlarm struct {
	NetworkFlow `yaml:"flow" mapstructure:"flow"`
	PacketLoss  `yaml:"packet_loss" mapstructure:"packet_loss"`
}

// 设备物理状态监控类设置
type Temperature struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"50"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"65"`
}

// DeviceStatus 设备物理状态 告警设置 (目前不支持采集这玩意的OID节点值)
type DeviceStatus struct {
	Temperature `yaml:"temperature" mapstructure:"temperature"`
}

type AlarmConfig struct {
	CPU     CPUAlarm     `mapstructure:"cpu" yaml:"cpu"`
	Memory  MemoryAlarm  `mapstructure:"memory" yaml:"memory"`
	Network NetworkAlarm `mapstructure:"network" yaml:"network"`
	Device  DeviceStatus `yaml:"device" mapstructure:"device"`
}

type Config struct {
	Server server
	Log    log

	SqliteDB sqliteDB `yaml:"sqliteDB"`

	// LLM配置
	API
	SiliconFlow

	// 告警设置
	Alarm AlarmConfig `mapstructure:"alarm" yaml:"alarm"`
}

var config Config

// LocateRootDir 获取项目根目录, 以`main.go`作为根目录判断标志; 找不到就返回当前目录"."
func LocateRootDir(flagFile string) (string, error) {
	if flagFile == "" {
		flagFile = "main.go"
	}

	pwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	var pwdPartials []string
	if runtime.GOOS == "windows" {
		pwdPartials = strings.Split(pwd, "\\")
		pwdPartials[0] = pwdPartials[0] + "\\"
	} else {
		pwdPartials = strings.Split(pwd, "/")
	}
	var currCwd string
	for i := len(pwdPartials) - 1; i >= 0; i-- {
		currCwd = filepath.Join(pwdPartials[:i]...)
		if _, err := os.Stat(filepath.Join(currCwd, flagFile)); err == nil {
			return currCwd, nil
		}
		// log2.Printf("当前遍历到的路径为%v", currCwd)
	}

	return ".", nil
}

const confFileName = "config"
const confFileType = "yaml"
const confDir = "."

func GetConfig() *Config {
	if config != (Config{}) {
		return &config
	}

	if err := defaults.Set(&config); err != nil {
		log2.Fatalf("无法设置config默认值: %v", err)
	}

	viper.SetConfigName("config")
	_, err := LocateRootDir("")
	if err != nil {
		panic(fmt.Sprintf("无法获取项目根目录: %v", err))
	}
	root := "."
	viper.AddConfigPath(root) // 项目根目录
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log2.Printf(fmt.Sprintf("配置加载异常: %v", err))
		// 以防蜜汁加载异常
	}

	viper.SetDefault("log.filename", fmt.Sprintf(
		"./log/server-%v.log", time.Now().Format("2006-01-02"),
	))

	if err := viper.Unmarshal(&config); err != nil {
		panic(fmt.Sprintf("配置解析异常: %v", err))
	}

	config.Server.Root = root
	config.Log.Filename, _ = filepath.Abs(config.Log.Filename)
	config.SqliteDB.DB.File, _ = filepath.Abs(config.SqliteDB.DB.File)

	// log2.Printf("全局配置: \n%#v\n", config)
	// config.DB.Load()
	// fmt.Printf("sqlite数据库配置: \n%#v\n", config.DB)

	return &config
}
func (conf *Config) Save() {
	dir, err := filepath.Abs(confDir)
	if err != nil {
		log2.Printf("无法获取配置目录, 无法保存配置")
		return
	}

	target := filepath.Join(dir, fmt.Sprintf("%s.%s", confFileName, confFileType))

	yamlBytes, err := yaml.Marshal(conf)
	if err != nil {
		log2.Printf("无法序列化配置: %v, 无法保存配置", err)
		return
	}

	err = os.WriteFile(target, yamlBytes, 0644)
	if err != nil {
		log2.Printf("无法写入配置: %v", err)
		return
	}
	log2.Printf("配置已回写至: %s", target)
}

func GetConfigFromPath(path string) *Config {
	if config != (Config{}) {
		return &config
	}

	viper.SetConfigName("config")
	_, err := LocateRootDir("")
	if err != nil {
		panic(fmt.Sprintf("无法获取项目根目录: %v", err))
	}
	viper.AddConfigPath(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		log2.Printf(fmt.Sprintf("配置加载异常: %v", err))
		// 以防蜜汁加载异常
	}

	viper.SetDefault("log.filename", fmt.Sprintf(
		"./log/server-%v.log", time.Now().Format("2006-01-02"),
	))

	if err := viper.Unmarshal(&config); err != nil {
		panic(fmt.Sprintf("配置解析异常: %v", err))
	}

	config.Server.Root = path
	config.Log.Filename, _ = filepath.Abs(config.Log.Filename)
	config.SqliteDB.DB.File, _ = filepath.Abs(config.SqliteDB.DB.File)

	// fmt.Printf("全局配置: \n%#v\n", config)
	// config.DB.Load()
	// fmt.Printf("sqlite数据库配置: \n%#v\n", config.DB)

	return &config
}
