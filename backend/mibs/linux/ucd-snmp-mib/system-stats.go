package ucd_snmp_mib

const (
	SSIndex         = ".1.3.6.1.4.1.2021.11.1.0"
	SSErrorName     = ".1.3.6.1.4.1.2021.11.2.0"
	SSSwapIn        = ".1.3.6.1.4.1.2021.11.3.0"
	SSSwapOut       = ".1.3.6.1.4.1.2021.11.4.0"
	SSIOSent        = ".1.3.6.1.4.1.2021.11.5.0"
	SSIOReceive     = ".1.3.6.1.4.1.2021.11.6.0"
	SSSysInterrupts = ".1.3.6.1.4.1.2021.11.7.0"
	SSSysContext    = ".1.3.6.1.4.1.2021.11.8.0"

	// SSCpuUser 表示用户态CPU使用率百分比
	// 该值表示CPU在用户态（非内核）执行进程的时间百分比
	// 在性能分析中，较高数值可能表明应用程序正在积极使用CPU资源
	SSCpuUser      = ".1.3.6.1.4.1.2021.11.9.0"
	SSCpuUserIndex = ".1.3.6.1.4.1.2021.11.9"

	// SSCpuSystem 表示系统态（内核态）CPU使用率百分比
	// 该值表示CPU在内核态执行系统调用的时间百分比
	// 较高的数值可能表明系统正在进行大量内核操作，如I/O处理或系统调用
	SSCpuSystem      = ".1.3.6.1.4.1.2021.11.10.0"
	SSCpuSystemIndex = ".1.3.6.1.4.1.2021.11.10"

	// SSCpuIdle 表示CPU空闲时间百分比
	// 该值表示CPU未被使用的空闲时间百分比
	// 在健康系统中，此值应保持在一个合理的范围内，过低可能表示系统过载
	SSCpuIdle      = ".1.3.6.1.4.1.2021.11.11.0"
	SSCpuIdleIndex = ".1.3.6.1.4.1.2021.11.11"

	// SSCpuRawUser 表示用户态CPU原始时间（ticks）
	// 提供原始的累计用户态CPU时间，单位为ticks（时钟滴答）
	// 相比百分比值，原始值更适合计算时间段内的实际CPU使用情况
	SSCpuRawUser      = ".1.3.6.1.4.1.2021.11.50.0"
	SSCpuRawUserIndex = ".1.3.6.1.4.1.2021.11.50"

	// SSCpuRawNice 表示低优先级（nice）用户态CPU原始时间（ticks）
	// 提供原始的低优先级用户态CPU时间累计值
	// nice值较低的进程所消耗的CPU时间会被计入此项
	SSCpuRawNice      = ".1.3.6.1.4.1.2021.11.51.0"
	SSCpuRawNiceIndex = ".1.3.6.1.4.1.2021.11.51"

	// SSCpuRawSystem 表示系统态CPU原始时间（ticks）
	// 提供原始的系统态CPU时间累计值
	// 用于精确计算内核态CPU使用情况
	SSCpuRawSystem      = ".1.3.6.1.4.1.2021.11.52.0"
	SSCpuRawSystemIndex = ".1.3.6.1.4.1.2021.11.52"

	// SSCpuRawIdle 表示CPU空闲原始时间（ticks）
	// 提供原始的CPU空闲时间累计值
	// 可用于计算精确的CPU利用率变化趋势
	SSCpuRawIdle      = ".1.3.6.1.4.1.2021.11.53.0"
	SSCpuRawIdleIndex = ".1.3.6.1.4.1.2021.11.53"

	// SSCpuRawWait 表示I/O等待CPU原始时间（ticks）
	// 提供原始的CPU等待I/O完成的时间累计值
	// 高数值通常表示系统存在I/O瓶颈
	SSCpuRawWait      = ".1.3.6.1.4.1.2021.11.54.0"
	SSCpuRawWaitIndex = ".1.3.6.1.4.1.2021.11.54"

	// SSCpuRawKernel 表示内核态CPU原始时间（ticks）
	// 提供原始的内核态CPU时间累计值
	// 包含除中断处理外的所有内核操作时间
	SSCpuRawKernel      = ".1.3.6.1.4.1.2021.11.55.0"
	SSCpuRawKernelIndex = ".1.3.6.1.4.1.2021.11.55"

	// SSCpuRawInterrupt 表示中断处理CPU原始时间（ticks）
	// 提供原始的硬件中断处理时间累计值
	// 高数值可能表示系统正处理大量硬件中断事件
	SSCpuRawInterrupt      = ".1.3.6.1.4.1.2021.11.56.0"
	SSCpuRawInterruptIndex = ".1.3.6.1.4.1.2021.11.56"

	SSIORawSent     = ".1.3.6.1.4.1.2021.11.57.0"
	SSIORawReceive  = ".1.3.6.1.4.1.2021.11.58.0"
	SSRawInterrupts = ".1.3.6.1.4.1.2021.11.59.0"
	SSRawContexts   = ".1.3.6.1.4.1.2021.11.60.0"
	SSCpuRawSoftIRQ = ".1.3.6.1.4.1.2021.11.61.0"
	SSRawSwapIn     = ".1.3.6.1.4.1.2021.11.62.0"
	SSRawSwapOut    = ".1.3.6.1.4.1.2021.11.63.0"
)
