package v1

import (
	"backend/DTO"
	"backend/common"
	"backend/entity/models"
	_ "backend/mibs/standard-mib"
	"backend/utilities"
	"errors"
	"strings"
	"time"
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

/*
Monitor 监控器底层接口

不论是Linux、Windows还是Cisco监控器, 都应实现该接口
*/
type Monitor interface {
	GetOSType() string
	GetTarget() string
	GetPort() uint16
	GetVersion() uint

	Connect() error

	// GetSysDescr 获取系统描述信息
	GetSysDescr() (*string, error)
	// GetSysUpTime 获取系统运行时间, 单位为 0.01秒或10毫秒
	GetSysUpTime() (uint32, error)
	// GetMetrics 获取系统信息
	GetMetrics() (*models.SystemMetrics, error)
	GetCPUStats() (*models.CPUStat, error)
	// GetMemoryStats 获取内存使用率
	GetMemoryStats() (*models.MemoryStat, error)
	/*
		GetIfStats 获取网络接口信息

		主要关注以下四个指标:
			- ifDescr String 网卡名称, 如eth0
			- ifInOctets int 网卡入流量, 单位为字节; 这是累计值, 需要自行计算差值
			- ifOutOctets int64 网卡出流量, 单位为字节; 这是累计值, 需要自行计算差值
			- ifOperStatus int64 网卡状态, 1表示开启, 2表示离线
			- ifInErrors int64 网卡入站错误包数; 如果这个数目在升高, 说明网线或交换机有问题

		**注意事项**:
			- ifTable是表结构的OID, 服务器有几个网卡就会有几个表, 每个表里都分别有一堆节点
			实现的时候注意先用walk遍历可用的ifDescr OID, 再分别获取各个网卡的出入口流量, 错误包数等信息
			- 并且由于lo本地回环接口、Docker容器接口和TUN隧道接口也会被算在内, 需要结合ifOperStatus过滤不活跃的接口、
			ifDescr过滤lo、Docker*等不具有实际网络意义的接口
			- ifOutOctets和ifInOctets原生是32位的, 用来表示流量字节, 很快就会溢出, 我们需要使用来自ifXTable的
			ifHCInOctets和ifHCOutOctets, 它们是64位的, 用来表示流量字节, 溢出的概率很低, 我们使用它们来代替
			ifInOctets和ifOutOctets

		补充说明:
			- ifHCInOctets和ifHCOutOctets在IF-MIB中, 如果使用的是MIB Browser, 需要自己手动加载
	*/
	GetIfStats() (map[string]models.NetIfStats, error)
	// GetDiskStats 获取磁盘统计信息
	GetDiskStats() (map[string]models.DiskStats, error)

	// V2版本

	GetMetricsV2(duration time.Duration) (*models.SystemMetrics, error)

	// Close 关闭连接
	Close() error
}

func NewMonitor(cfg *DTO.AgentConfigDTO) (Monitor, error) {
	switch cfg.OSType {
	case "linux":
		m := &LinuxMonitor{}
		utilities.Req2Record(cfg, m)
		return m, nil
	case "windows":
		m := &WindowsMonitor{}
		utilities.Req2Record(cfg, m)
		return m, nil
	default:
		return nil, common.ErrNotSupportOS
	}
}
func DefaultMonitor(cfg *DTO.AgentConfigDTO) Monitor {
	m := &LinuxMonitor{}
	utilities.Left2Right(cfg, m)
	return m
}
