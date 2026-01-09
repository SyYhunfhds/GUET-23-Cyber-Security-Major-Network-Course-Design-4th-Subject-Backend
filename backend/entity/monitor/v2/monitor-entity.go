package v2

import (
	"backend/DTO"
	"backend/common"
	"backend/utilities"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gosnmp/gosnmp"
)

const (
	Linux   = "linux"
	Windows = "windows"
	Cisco   = "cisco"
)

var (
	ErrRequestTimeout  = errors.New("SNMP 请求超时, 请检查与客户端的连接")
	ErrSNMPValueAssert = errors.New("SNMP 获取数据类型断言错误")
)

func errMatch(err error) (error, string) {
	errMsg := err.Error()

	switch {
	case strings.Contains(errMsg, "timeout"):
		return ErrRequestTimeout, errMsg
	default:
		return err, errMsg
	}
}

// getOidIndex 获取OID索引(不是前面那一大段, 是最后那一段索引后缀)
func getOidIndex(oid string) string {
	idx := strings.LastIndex(oid, ".")
	return oid[idx:]
}

func sysDescr2sysAlias(sysDescr string) (sysAlias string) {
	switch {
	case strings.Contains(sysDescr, "Linux"):
		return "linux"
	case strings.Contains(sysDescr, "Windows"):
		return "windows"
	case strings.Contains(sysDescr, "Cisco"):
		return "cisco"
	default:
		return ""
	}
}

// notVirIf 判断是否为非虚拟网络接口; 用于Linux设备中
func notVirIf(ifName string) bool {
	notLoopBack := strings.HasPrefix(ifName, "lo")
	notDockerIf := strings.HasPrefix(ifName, "docker")
	notVirtual := !strings.HasPrefix(ifName, "veth")

	return !notLoopBack && !notDockerIf && notVirtual
}

// MonitorV2 监控器V2接口
type MonitorV2 interface {
	// Connect 创建连接
	Connect() error
	// Disconnect 断开连接
	Disconnect() error

	// GetByOIDs 简化从GET方法中获取SNMP响应的操作
	GetByOIDs(oids []string) ([]gosnmp.SnmpPDU, error)
	// UnsafeGetByOIDs 获取SNMP响应, 但不加锁
	UnsafeGetByOIDs(oids []string) ([]gosnmp.SnmpPDU, error)

	// GetOSType 获取操作系统类型
	GetOSType() string
	// GetTarget 获取目标地址
	GetTarget() string
	// GetPort 获取端口号
	GetPort() uint16
	// GetVersion 获取SNMP版本
	GetVersion() uint

	// GetSysDescr 获取系统描述
	GetSysDescr() (string, error)
	// GetSysAlias 获取短名称
	GetSysAlias() (string, error)
	// GetSysName 获取系统名称
	GetSysName() (string, error)
	// GetSysContact 获取系统联系人
	GetSysContact() (string, error)
	// GetSysLocation 获取系统位置
	GetSysLocation() (string, error)
	// GetSysUpTime 获取系统运行时间
	GetSysUpTime() (uint32, error)
	// GetCPUStat 获取CPU统计信息
	GetCPUStat() (*RawCPUStat, error)
	// GetMemoryStat 获取内存统计信息
	GetMemoryStat() (*RawMemoryStat, error)
	// GetDiskStats 获取磁盘统计信息
	GetDiskStats() (CalcedDiskStats, error)
	// NetIfStats 获取网络接口统计信息
	NetIfStats() (RawNetIfStats, error)

	// GetSystemMetrics 获取系统指标
	GetSystemMetrics() (*RawSystemMetrics, error)
}

func NewMonitor(cfg *DTO.AgentConfigDTO) (MonitorV2, error) {
	switch cfg.OSType {
	case Linux:
		return NewLinuxMonitorV2(cfg)
	default:
		return nil, common.ErrNotSupportOS
	}
}
func DefaultMonitor(cfg *DTO.AgentConfigDTO) MonitorV2 {
	m := &LinuxMonitorV2{}
	utilities.Left2Right(cfg, m)
	return m
}

// Base monitor基类, 包含公有字段与connect、disconnect方法
type Base struct {
	Target      string
	Port        uint16
	RWCommunity string
	ROCommunity string
	Version     uint

	// mu 互斥锁, 用于在协程环境下锁住client对象
	/*
		GoSNMP实例所发送的报文是独立的，但客户端实例缓冲区不是线程安全的
		多个协程抢占同一个client实例时可能会污染彼此的缓冲区, 轻则无法
		获取到响应，重则获取到类型错误的数据，导致Panic

		但事实上, 更好的方法是使用sync.Pool池化gosnmp client实例, 这样既不会
		消耗会话资源, 还能真正解放go协程的威力
	*/
	mu     sync.Mutex
	client *gosnmp.GoSNMP
}

func (b *Base) Connect() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.Version > 2 {
		panic("尚不支持SnmpV3连接")
	}
	// 默认使用只读团体名称创建连接
	b.client = &gosnmp.GoSNMP{
		Target:    b.Target,
		Port:      b.Port,
		Community: b.ROCommunity,
		Version:   gosnmp.Version2c,
		Timeout:   1 * time.Second,
		Retries:   0,
	}
	return b.client.Connect()
}
func (b *Base) Disconnect() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	// client和client conn实例都不为空的情况, 才执行Close
	// 可能有些时候client已经实例化好了, 但会话掉了, 这时如果Disconnect也会panic
	if b.client != nil && b.client.Conn != nil {
		return b.client.Conn.Close() // Close the network connection
	}
	return nil
}
func (b *Base) upgrade() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.client.Community = b.RWCommunity
}
func (b *Base) downgrade() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.client.Community = b.ROCommunity
}
func (b *Base) GetTarget() string {
	return b.Target
}
func (b *Base) GetPort() uint16 {
	return b.Port
}
func (b *Base) GetVersion() uint {
	return b.Version
}
func (b *Base) GetByOIDs(oids []string) (res []gosnmp.SnmpPDU, err error) {
	b.mu.Lock() // 给Client实例加锁
	defer b.mu.Unlock()

	if b.client == nil {
		return res, common.ErrAgentNotConnect
	}

	result, err := b.client.Get(oids)
	if err != nil {
		return nil, err
	}
	return result.Variables, nil
}
func (b *Base) UnsafeGetByOIDs(oids []string) (res []gosnmp.SnmpPDU, err error) {
	if b.client == nil {
		return res, common.ErrAgentNotConnect
	}
	result, err := b.client.Get(oids)
	if err != nil {
		return nil, err
	}
	return result.Variables, nil
}
