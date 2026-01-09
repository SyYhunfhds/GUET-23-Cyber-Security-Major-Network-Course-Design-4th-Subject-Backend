# 项目开发日志 - 异步动作分发器与任务队列系统

## 日期：2025-12-24

## 项目进展

### 主要组件

1. **动作分发器 (Action Dispatcher)**
   - 定义了多个预设的SNMP监控动作，包括：
     - KSimpleInventoryDetect: 基础资产发现
     - KCoreHealthCheck: 核心健康自检
     - KFullSystemSnapshot: 全量系统快照
     - KStorageAndNetworkOverview: 存储与网络概览
     - KHeartbeat: 心跳/连接活性检测
     - KRemoteReboot: 远程重启
   - 提供了固定动作和扩展动作两种接口

2. **任务队列管理器 (Job Hub)**
   - 实现了两级缓冲通道：一级缓冲(32)和二级缓冲(128)
   - 工作协程池(默认16个协程)
   - 任务状态管理：等待、运行中、完成、失败、取消、异常退出
   - 任务持久化机制，支持任务恢复

3. **SSE任务结果推送器 (SSE Task Pusher)**
   - 实现了任务结果的实时推送
   - 支持多客户端订阅
   - 提供了任务结果的扇出分发机制

### 架构优点

1. **模块化设计**
   - 任务执行器、动作分发器、结果推送器职责分离
   - 代码结构清晰，易于维护和扩展

2. **高并发支持**
   - 使用协程池处理任务，支持并发执行多个监控动作
   - 两级缓冲通道设计，提高系统吞吐量

3. **容错机制**
   - 任务状态管理，支持异常恢复
   - 任务持久化，系统重启后可恢复未完成任务
   - 优雅的错误处理和日志记录

4. **实时通信**
   - SSE推送机制，支持前端实时获取任务结果
   - 客户端订阅/取消订阅机制

### 架构缺点及问题

1. **并发安全问题**
   - 在[async-job-routine-pool-hub.go](file:///F:/GolangWorkspace/%E8%AE%A1%E7%BD%91%E8%AF%BE%E8%AE%BE/backend/hubs/v2/async-job-routine-pool-hub.go)中发现过WG计数器并发问题：
     ```
     2025/12/22 14:03:57 JobHubExecutor 发生异常: sync: negative WaitGroup counter
     起因是wait.Add是在协程池外调用的, 而wait.Done是在协程池内调用的——如果worker累计运行次数大于协程总数, 就会把wait内部计时器扣成负数
     ```

2. **数据序列化问题**
   - 数据库字段序列化错误：
     ```
     2025/12/22 18:02:56 SQL logic error: row value misused (1)
     ```
   - uint类型转换错误：
     ```
     converting driver.Value type int64 ("-8012094566228870442") to a uint: invalid syntax
     ```

3. **数据结构设计问题**
   - ActionResult内部字段为私有变量导致序列化失败

4. **资源管理**
   - 通道关闭后仍可能有数据写入风险
   - 需要更好的资源清理机制

### 修复与改进措施

1. **并发安全修复**
   - 修正WG计数器的使用方式，确保Add和Done的正确配对
   - 在[NewJobHubExecutor](file://F:\GolangWorkspace\计网课设\backend\hubs\v2\async-job-routine-pool-hub.go#L141-L154)中添加了[AvailFixedCodes](file://F:\GolangWorkspace\计网课设\backend\hubs\v2\async-job-routine-pool-hub.go#L139-L139)字段，为所有动作码添加意图描述

2. **数据序列化修复**
   - 修正GORM序列化器配置
   - 确保数据结构的可序列化性

3. **错误处理增强**
   - 添加了recover机制防止panic导致程序崩溃
   - 改进错误日志记录

### 技术亮点

1. **SNMP监控集成**
   - 统一的监控接口设计
   - 支持多种SNMP操作类型

2. **任务调度机制**
   - 支持定时任务和一次性任务
   - 任务状态跟踪和结果推送

3. **扩展性设计**
   - 预留扩展动作接口
   - 支持自定义OID查询

## 下一步计划 (不会考虑)

1. 进一步优化并发安全性，确保所有共享资源的线程安全
2. 完善任务调度策略，支持更多调度模式
3. 增强错误恢复机制，提高系统稳定性
4. 添加更多监控指标和性能统计
5. 优化数据库查询性能，减少序列化开销
6. 增加监控告警功能，及时发现和处理异常情况