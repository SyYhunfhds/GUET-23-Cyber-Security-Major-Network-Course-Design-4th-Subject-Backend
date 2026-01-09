package load_thresold_config_test

import (
	"fmt"
	"log"
	"testing"

	"github.com/creasty/defaults"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

// CPU类设置
type CPUUsage struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"0.75"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"0.9"`
}

// CPUAlarm CPU 告警设置
type CPUAlarm struct {
	CPUUsage `yaml:"usage" mapstructure:"usage"`
}

// 内存类设置

type MemoryUsage struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"0.8"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"0.9"`
}

// MemoryAlarm 内存 告警设置
type MemoryAlarm struct {
	MemoryUsage `yaml:"usage" mapstructure:"usage"`
}

// 网络流量类设置
// NetworkFlow 流量阈值
type NetworkFlow struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"0.7"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"0.85"`
}

// PacketLoss 丢包率
type PacketLoss struct {
	// Warning 警报阈值
	Warning float64 `mapstructure:"warning" yaml:"warning" default:"0.001"`
	// Critical 紧急阈值
	Critical float64 `mapstructure:"critical" yaml:"critical" default:"0.1"`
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
	Alarm AlarmConfig `mapstructure:"alarm" yaml:"alarm"`
}

func getConfig() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("无法读取配置文件: %v", err)
	}

	conf := &Config{}
	if err := defaults.Set(conf); err != nil {
		log.Fatalf("无法设置默认值: %v", err) // 无法设置默认值的话那就不用跑了
	}

	metadate := &mapstructure.Metadata{}
	if err := viper.Unmarshal(conf, func(c *mapstructure.DecoderConfig) {
		c.Metadata = metadate
	}); err != nil {
		log.Printf("无法解析配置文件: %v", err)
	}

	return conf
}

func TestLoadConfig(t *testing.T) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		t.Errorf("无法读取配置文件: %v", err)
		return
	}

	conf := &Config{}
	metadate := &mapstructure.Metadata{}
	if err := viper.Unmarshal(conf, func(c *mapstructure.DecoderConfig) {
		c.Metadata = metadate
	}); err != nil {
		t.Errorf("无法解析配置文件: %v", err)
		return
	}

	if len(metadate.Unused) > 0 {
		fmt.Printf("未使用的配置项: %#v", metadate.Unused)
		t.Errorf("存在未使用的配置项")
		return
	}

	log.Printf("CPU 告警设置: %+v", conf.Alarm.CPU)
}

func TestSetAndLoadConfig(t *testing.T) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		t.Errorf("无法读取配置文件: %v", err)
		return
	}

	conf := &Config{}
	if err := defaults.Set(conf); err != nil {
		t.Errorf("无法设置默认值: %v", err)
		return
	}

	metadate := &mapstructure.Metadata{}
	if err := viper.Unmarshal(conf, func(c *mapstructure.DecoderConfig) {
		c.Metadata = metadate
	}); err != nil {
		t.Errorf("无法解析配置文件: %v", err)
		return
	}

	if len(metadate.Unused) > 0 {
		fmt.Printf("未使用的配置项: %#v", metadate.Unused)
		t.Errorf("存在未使用的配置项")
		return
	}

	log.Printf("内存 告警设置: %+v", conf.Alarm.Memory)
}

func TestLoadAndReadNetConfig(t *testing.T) {
	conf := getConfig()

	if conf.Alarm.Network == (NetworkAlarm{}) {
		t.Errorf("无法读取网络告警配置")
		return
	}

	log.Printf("网络 告警设置: %+v", conf.Alarm.Network)
}

func TestLoadAndReadDeviceConfig(t *testing.T) {
	conf := getConfig()

	if conf.Alarm.Device == (DeviceStatus{}) {
		t.Errorf("无法读取设备状态告警配置")
		return
	}

	log.Printf("设备状态 告警设置: %+v", conf.Alarm.Device)
}
