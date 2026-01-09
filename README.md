# 🛡️ NetSentinel (网哨)

> **基于大语言模型 (LLM) 与 SNMP 的 AIOps 智能网络监控平台** > *An Intelligent Network Monitoring System powered by LLM, SNMP, and Go.*

![Go](https://img.shields.io/badge/Backend-Go-blue?logo=go)
![React](https://img.shields.io/badge/Frontend-React-61DAFB?logo=react)
![SNMP](https://img.shields.io/badge/Protocol-SNMPv2c%2Fv3-orange)
![License](https://img.shields.io/badge/License-MIT-green)

## 📖 项目简介 (Introduction)

**NetSentinel** 是一个现代化的网络运维监控系统，旨在解决传统 SNMP 运维中“指令复杂、查询繁琐、门槛高”的痛点。

本项目引入 **AIOps (智能运维)** 理念，实现了从“人找数据”到“数据找人”的转变。用户无需记忆晦涩的 SNMP OID，只需通过自然语言（如“查询核心路由器的负载情况”）与系统交互，系统即可自动识别意图、调度采集任务并可视化反馈结果。

## 🌟 核心功能 (Key Features)

### 1. 🤖 AI 智能运维助手 (AI Copilot)
- **自然语言交互**：集成 LLM（大语言模型）网关，支持用户使用口语化指令进行网络管理。
- **意图识别与转译**：自动将自然语言转换为结构化的 SNMP 操作指令（Target, OID, Action）。
- **智能诊断**：基于 AI 对返回的监控数据进行初步分析，识别潜在的网络异常（如流量突增、丢包率异常）。

### 2. 📊 服务器集群全景看板 (Cluster Dashboard)
- **上帝视角**：提供网络拓扑的可视化展示，实时呈现核心交换机、路由器及服务器集群的在线状态。
- **红绿灯健康度**：基于 ICMP/SNMP 心跳检测，直观展示设备的健康状况（Online/Critical）。

### 3. 📉 单机深度监控 (Node Telemetry)
- **实时指标采集**：
    - **CPU & 内存**：基于 Host-Resources-MIB 的资源水位监测。
    - **接口流量**：实时计算入站/出站速率 (Inbound/Outbound Kbps)，支持波形图展示。
    - **系统信息**：Uptime、Hostname、OS 版本等基础资产盘点。
- **高性能采集架构**：后端采用 **消息队列 (Message Queue)** 削峰填谷，确保在高并发查询下的系统稳定性。

### 4. 🛡️ 企业级安全架构 (Security & Architecture)
- **读写分离与权限控制**：严格限制 AI 的操作权限（如仅允许 GET/WALK，高危 SET 操作需二次确认）。
- **安全审计**：全链路日志记录与代码审计，防止 Prompt Injection（提示词注入）攻击。

## 页面效果展示
*不代表最终成品*
![img.png](assets/img.png)

---

## 🛠️ 技术栈 (Tech Stack)

### 后端 (Core)
- **语言**: Go (Golang) 1.21+
- **框架**: Gin
- **SNMP库依赖**: `gosnmp` (高性能SNMP客户端库)
- **数据库**: SQLite (内嵌时间相关缓存)
- **并发**: Goroutines + 缓冲通道 (作为内部消息队列)

### 前端 (UI)
- **框架**: React.js
- **可视化**: ECharts / Recharts
- **HTTP客户端**: Axios (with Interceptors)

### AI操作
- **模型接口**: Gemini API对接(兼容Kimi API和Qwen API)
- **提示词工程**: 上下文相关的精准OID映射.

---

## 🧩 系统架构 (Architecture)
![用户交互流程.drawio.svg](assets/%E7%94%A8%E6%88%B7%E4%BA%A4%E4%BA%92%E6%B5%81%E7%A8%8B.drawio.svg)

## 项目分工

- Team Lead / Backend: 架构设计、Go 后端开发、SNMP 协议对接、LLM微调
- UI Engineer,React: 前端架构、组件封装、数据可视化、交互设计
- Security Audit: 渗透测试、API 安全加固、代码审计、漏洞报告
- Documentation: 需求分析、项目文档撰写、PPT 制作

***

## 技术栈

### 后端: **Go**
- **数据库**: 
    - Sqlite——用于单机单文件存储和缓存
    - Gorm——ORM依赖
- **后端框架**: Gin
- **日志**: Zap
- **配置加载和管理**: Viper

### 前端: **React**

### 测试
- **业务测试**: Go-testing标准库
- **渗透测试**: Yakit