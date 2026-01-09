# NetSentinel 项目规划概要

## 1\. 项目定位 (Product Definition)

**NetSentinel** 是一个轻量级、现代化的服务器运维监控大屏系统。
它以 **Go 语言** 为后端核心，通过 **SNMP 协议** 实现对服务器集群的无侵入式监控，并集成 **LLM (大语言模型)** 作为智能助手，提供自然语言查询和辅助故障诊断功能。

* **核心理念：** 实时监控可视化 + 运维交互自然化。
* **目标用户：** 中小型企业运维团队、实验室服务器管理员。

## 2\. 系统架构 (Architecture)

为了保证开发效率和系统稳定性，采用经典的前后端分离架构，辅以 AI 服务层。

```mermaid
graph TD
    User[用户/运维人员] --> Frontend["前端 Dashboard (Vue/React)"]
    Frontend --> API_GW["Go 后端 API 网关"]
    
    subgraph "后端核心 (Go)"
        API_GW --> Poller["SNMP 轮询器 (Goroutines)"]
        API_GW --> AI_Svc["LLM 交互服务"]
        Poller -->|SNMP v2c/v3| Linux["目标服务器 (Net-SNMP)"]
    end
    
    subgraph "数据存储"
        Poller --> TSDB["(时序数据库 Prometheus/InfluxDB)"]
        Poller --> RDB["(关系型数据库 SQLite)"]
    end
    
    subgraph "AI 能力"
        AI_Svc --> LLM_API["大模型 API (Gemini/Kimi K2/Qwen)"]
    end
```
![img.png](assets/imgfdsfds.png)

## 3\. 核心功能模块 (Core Features)

### 3.1 基础监控 (Base Monitoring) - *务实基础*

基于已验证的 `gosnmp` 库，实现对 Linux 服务器（Net-SNMP）的核心指标采集。

* **系统概览：** 主机名、运行时间 (`sysUpTime`)、系统描述 (`sysDescr`)。
* **资源负载 (UCD-SNMP)：**
    * CPU 使用率 (`ssCpuIdle` 反算)。
    * 内存使用率 (物理/虚拟内存 `memTotalReal` / `memAvailReal`)。
    * 平均负载 (Load Average 1/5/15min)。
* **网络流量：** 接口流量统计 (`ifInOctets`/`ifOutOctets`)，计算实时速率。

### 3.2 智能运维助手 (AI Copilot) - *创新亮点*

利用 LLM 解决传统运维“门槛高、排查慢”的痛点。

* **自然语言查询：**
    * *用户输入：* “帮我看看服务器 192.168.1.10 现在卡不卡？”
    * *系统执行：* 自动转化为 SNMP 查询负载和 CPU，返回数据并由 AI 总结：“目前负载较低（0.1），CPU 空闲率为 98%，运行流畅。”
* **故障辅助诊断：**
    * 当监控值超过阈值（如内存 \> 90%），AI 结合系统日志或并发进程数，给出可能的排查建议（如“可能存在内存泄漏，建议检查 Java 进程”）。
* **MIB 解释器：**
    * 将晦涩的 OID 或错误码（如 `Generic Error`）翻译成人类可读的解释。

### 3.3 安全与控制 (Security & Control)

* **多协议支持：** 同时支持 SNMP v2c（内网）和 **SNMP v3**（AuthPriv 加密模式，已验证）。
* **基础控制：** 支持修改简单的系统信息（如 `sysLocation`、`sysContact`）以验证写权限。

## 4\. 技术栈选型 (Tech Stack)

| 模块 | 技术选型 | 选择理由 |
| :--- | :--- | :--- |
| **后端语言** | **Go (Golang)** | 高并发天然优势（Goroutine），适合多设备同时轮询；`gosnmp` 库成熟。 |
| **Web 框架** | **Gin**  | 轻量、高性能，快速构建 RESTful API。 |
| **数据采集** | **SNMP v2c/v3** | 工业标准协议，无 Agent 部署压力（Linux 自带）。 |
| **数据库** | **Prometheus** (时序) + **SQLite** (元数据) | 监控数据的写入量大，Prometheus 是标准解；配置数据轻量化用 SQLite。 |
| **大模型** | **LangChain (Go版)** + **OpenAI API** | 快速接入推理能力，利用 Prompt Engineering 实现运维场景适配。 |

## 5\. 项目可行性分析 (Feasibility)

* **技术已验证：** 团队已完成 Go 语言下的 SNMP v3 加密连接、OID 数据读取与写入测试（Proof of Concept 已通过）。
* **边界清晰：** 初期仅专注于 Linux (Net-SNMP) 的核心指标，避免陷入适配万千设备的泥潭。
* **难点可控：**
    * *难点：* 流量速率计算。 *对策：* 后端缓存上一秒数据做差值计算。
    * *难点：* OID 兼容性。 *对策：* 采用“探测+适配器模式”，优先支持标准 MIB 和 UCD 扩展。

## 6\. 开发路线图 (Roadmap)

1.  **Phase 1（核心层）：** 搭建 Go 后端，实现多路并发轮询 `sysUpTime` 和 `Load Average`，数据存入数据库。
2.  **Phase 2（展示层）：** 前端页面开发，通过 ECharts/Chart.js 渲染实时流量图表。
3.  **Phase 3（智能层）：** 接入 LLM API，实现“基于当前监控数据的对话窗口”。
4.  **Phase 4（完善）：** 增加告警阈值设置和 SNMP v3 配置界面。

-----

### 模拟答辩QA

1.  **为什么选 Go？** 
   * 答辩时强调：监控系统本质是**I/O 密集型**任务（不停地发包收包）。Go 的协程（Goroutine）模型比 Java/Python 更适合在低资源消耗下监控成百上千台设备。
2.  **LLM 是噱头吗？** 
   * 强调：我们不是为了加 AI 而加 AI。SNMP 的数据极其枯燥（全是数字），LLM 的作用是**数据降维**——把 100 个指标瞬间总结成一句话：“网络健康，但磁盘快满了”。这叫**降低运维认知负荷\*\*。