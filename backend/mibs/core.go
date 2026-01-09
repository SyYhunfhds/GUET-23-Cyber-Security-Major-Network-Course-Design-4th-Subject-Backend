package mibs

import (
	ucd_snmp_mib "backend/mibs/linux/ucd-snmp-mib"
	standard_mib "backend/mibs/standard-mib"
)

// HumanReadableOIDMap 将人类可读的创造性名词转换成相应的OID常量
var HumanReadableOIDMap = map[string]string{
	// Standard MIB 相关映射 - 更具描述性的键名
	"sys_info":      standard_mib.SysDescr,    // 系统信息
	"sys_object_id": standard_mib.SysObjectID, // 系统对象标识符
	"sys_up_time":   standard_mib.SysUpTime,   // 系统运行时间
	"sys_contact":   standard_mib.SysContact,  // 系统联系人
	"sys_name":      standard_mib.SysName,     // 系统名称
	"sys_location":  standard_mib.SysLocation, // 系统位置
	"sys_services":  standard_mib.SysServices, // 系统服务

	// UCD-SNMP-MIB 内存相关映射 - 更具描述性的键名
	"mem_index":          ucd_snmp_mib.MemIndex,        // 内存索引
	"mem_error_name":     ucd_snmp_mib.MemErrorName,    // 内存错误名称
	"swap_total":         ucd_snmp_mib.MemTotalSwap,    // 总交换空间
	"swap_available":     ucd_snmp_mib.MemAvailSwap,    // 可用交换空间
	"ram_total":          ucd_snmp_mib.MemTotalReal,    // 总物理内存
	"ram_available":      ucd_snmp_mib.MemAvailReal,    // 可用物理内存
	"mem_free":           ucd_snmp_mib.MemTotalFree,    // 空闲内存总量
	"swap_minimum":       ucd_snmp_mib.MemMinimumSwap,  // 最小交换空间
	"mem_shared":         ucd_snmp_mib.MemShared,       // 共享内存
	"mem_buffer":         ucd_snmp_mib.MemBuffer,       // 缓冲区内存
	"mem_cached":         ucd_snmp_mib.MemCached,       // 缓存内存
	"swap_error":         ucd_snmp_mib.MemSwapError,    // 交换区错误
	"swap_error_message": ucd_snmp_mib.MemSwapErrorMsg, // 交换区错误信息

	// UCD-SNMP-MIB 系统负载相关映射 - 更具描述性的键名
	"load_avg_index_1":     ucd_snmp_mib.LaIndex1,         // 负载平均值索引1
	"load_avg_index_2":     ucd_snmp_mib.LaIndex2,         // 负载平均值索引2
	"load_avg_index_3":     ucd_snmp_mib.LaIndex3,         // 负载平均值索引3
	"load_avg_name_1":      ucd_snmp_mib.LaNames1,         // 负载平均值名称1
	"load_avg_name_2":      ucd_snmp_mib.LaNames2,         // 负载平均值名称2
	"load_avg_name_3":      ucd_snmp_mib.LaNames3,         // 负载平均值名称3
	"load_avg_1min":        ucd_snmp_mib.LoadInOneMin,     // 1分钟负载平均值
	"load_avg_5min":        ucd_snmp_mib.LoadInFiveMin,    // 5分钟负载平均值
	"load_avg_15min":       ucd_snmp_mib.LoadInFifteenMin, // 15分钟负载平均值
	"load_config_1":        ucd_snmp_mib.LaConfig1,        // 负载配置1
	"load_config_2":        ucd_snmp_mib.LaConfig2,        // 负载配置2
	"load_config_3":        ucd_snmp_mib.LaConfig3,        // 负载配置3
	"load_integer_1":       ucd_snmp_mib.LaLoadInt1,       // 负载整数值1
	"load_integer_2":       ucd_snmp_mib.LaLoadInt2,       // 负载整数值2
	"load_integer_3":       ucd_snmp_mib.LaLoadInt3,       // 负载整数值3
	"load_float_1":         ucd_snmp_mib.LaLoadFloat1,     // 负载浮点值1
	"load_float_2":         ucd_snmp_mib.LaLoadFloat2,     // 负载浮点值2
	"load_float_3":         ucd_snmp_mib.LaLoadFloat3,     // 负载浮点值3
	"load_error_flag_1":    ucd_snmp_mib.LaErrorFlag1,     // 负载错误标志1
	"load_error_flag_2":    ucd_snmp_mib.LaErrorFlag2,     // 负载错误标志2
	"load_error_flag_3":    ucd_snmp_mib.LaErrorFlag3,     // 负载错误标志3
	"load_error_message_1": ucd_snmp_mib.LaErrMessage1,    // 负载错误信息1
	"load_error_message_2": ucd_snmp_mib.LaErrMessage2,    // 负载错误信息2
	"load_error_message_3": ucd_snmp_mib.LaErrMessage3,    // 负载错误信息3

	// UCD-SNMP-MIB 系统统计相关映射 - 更具描述性的键名
	"stat_index":            ucd_snmp_mib.SSIndex,           // 统计索引
	"stat_error_name":       ucd_snmp_mib.SSErrorName,       // 统计错误名称
	"swap_in_pages":         ucd_snmp_mib.SSSwapIn,          // 交换入页数
	"swap_out_pages":        ucd_snmp_mib.SSSwapOut,         // 交换出页数
	"io_bytes_sent":         ucd_snmp_mib.SSIOSent,          // IO发送字节数
	"io_bytes_received":     ucd_snmp_mib.SSIOReceive,       // IO接收字节数
	"sys_interrupts":        ucd_snmp_mib.SSSysInterrupts,   // 系统中断次数
	"sys_context_switches":  ucd_snmp_mib.SSSysContext,      // 系统上下文切换次数
	"cpu_user_time":         ucd_snmp_mib.SSCpuUser,         // CPU用户态时间
	"cpu_system_time":       ucd_snmp_mib.SSCpuSystem,       // CPU系统态时间
	"cpu_idle_time":         ucd_snmp_mib.SSCpuIdle,         // CPU空闲时间
	"cpu_raw_user":          ucd_snmp_mib.SSCpuRawUser,      // CPU原始用户态时间
	"cpu_raw_nice":          ucd_snmp_mib.SSCpuRawNice,      // CPU原始优先级时间
	"cpu_raw_system":        ucd_snmp_mib.SSCpuRawSystem,    // CPU原始系统态时间
	"cpu_raw_idle":          ucd_snmp_mib.SSCpuRawIdle,      // CPU原始空闲时间
	"cpu_raw_wait":          ucd_snmp_mib.SSCpuRawWait,      // CPU原始等待时间
	"cpu_raw_kernel":        ucd_snmp_mib.SSCpuRawKernel,    // CPU原始内核态时间
	"cpu_raw_interrupt":     ucd_snmp_mib.SSCpuRawInterrupt, // CPU原始中断时间
	"io_raw_bytes_sent":     ucd_snmp_mib.SSIORawSent,       // IO原始发送字节数
	"io_raw_bytes_received": ucd_snmp_mib.SSIORawReceive,    // IO原始接收字节数
	"raw_interrupts":        ucd_snmp_mib.SSRawInterrupts,   // 原始中断次数
	"raw_context_switches":  ucd_snmp_mib.SSRawContexts,     // 原始上下文切换次数
	"cpu_raw_soft_irq":      ucd_snmp_mib.SSCpuRawSoftIRQ,   // CPU原始软中断时间
	"raw_swap_in":           ucd_snmp_mib.SSRawSwapIn,       // 原始交换入
	"raw_swap_out":          ucd_snmp_mib.SSRawSwapOut,      // 原始交换出
}
