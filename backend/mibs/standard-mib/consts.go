package standard_mib

const (
	SysDescr    = ".1.3.6.1.2.1.1.1.0"
	SysObjectID = ".1.3.6.1.2.1.1.2.0"
	SysUpTime   = ".1.3.6.1.2.1.1.3.0"
	SysContact  = ".1.3.6.1.2.1.1.4.0"
	SysName     = ".1.3.6.1.2.1.1.5.0"
	SysLocation = ".1.3.6.1.2.1.1.6.0"
	SysServices = ".1.3.6.1.2.1.1.7.0"
)

const (
	// OidIfName 【索引映射】 接口名称 (例如 "eth0", "Gi0/1")
	// 用途：Walk 这个 OID，拿到所有接口的 Index 和 Name
	OidIfName = ".1.3.6.1.2.1.31.1.1.1.1"

	// OidIfHCInOctets 【入流量】 64位计数器 (Counter64)
	// 用途：获取下载流量 (Bytes)
	OidIfHCInOctets = ".1.3.6.1.2.1.31.1.1.1.6"

	// OidIfHCOutOctets 【出流量】 64位计数器 (Counter64)
	// 用途：获取上传流量 (Bytes)
	OidIfHCOutOctets = ".1.3.6.1.2.1.31.1.1.1.10"

	// OidIfAlias 【接口描述】 (可选但推荐) 管理员手动配置的备注
	// 用途：比如 "Uplink-to-Executor-Switch"，比 "eth0" 更直观
	OidIfAlias = ".1.3.6.1.2.1.31.1.1.1.18"

	// OidIfOperStatus 【接口状态】 (还是用旧表 ifTable 的，ifXTable 没重新定义这个)
	// 用途：过滤掉 Down 状态的接口 (1=Up, 2=Down)
	OidIfOperStatus = ".1.3.6.1.2.1.2.2.1.8"
)

// 磁盘指标

const (
	OidStorageDescr           = ".1.3.6.1.2.1.25.2.3.1.3"
	OidStorageType            = ".1.3.6.1.2.1.25.2.3.1.2"
	OidStorageTotalUnits      = ".1.3.6.1.2.1.25.2.3.1.5"
	OidStorageAllocationUnits = ".1.3.6.1.2.1.25.2.3.1.4"
	OidStorageUsed            = ".1.3.6.1.2.1.25.2.3.1.6"
)
