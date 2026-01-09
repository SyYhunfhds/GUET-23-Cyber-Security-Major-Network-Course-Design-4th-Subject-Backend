# LLM技术验证开发过程总结

## 项目概述

今天主要完成了对LLM（大语言模型）技术在项目中的集成验证，包括基础对话功能、流式推送、对话历史管理、数据库持久化以及模板提示词等功能的实现。

## 开发步骤

### 第零步：加载配置
- 由于测试代码需要上传到GitHub，API密钥等敏感信息外置在配置文件中
- 使用viper库加载yaml格式的配置文件
- 配置项包括：BaseURL、APIKey、ModelName
- 由于项目在国内使用，需要将openai客户端的API替换成国内AI服务

### 第一步：基础对话测试
- 实现了简单的对话功能
- 使用LangChainGo库连接LLM服务
- 解决了依赖问题：tiktoken-go是LangChainGo计算Token数量的底层依赖库，需要手动添加依赖
- 命令：`go get github.com/pkoukk/tiktoken-go`

### 第二步：流式推送对话
- 实现了SSE（Server-Sent Events）流式推送对话
- 使用Gin框架创建HTTP服务
- 设置了POST /chat接口接收用户消息
- 实现了流式响应并推送给前端

### 第三步：对话历史管理
- 认识到LLM本质上是无状态的，需要将"历史对话 + 当前问题"打包发送
- 创建了内存级记忆库，包含chatID、message类型定义和history结构体
- 实现了消息按UUID分组存储
- 设置了System Prompt作为助手角色定义
- 实现了历史消息长度限制，避免Token消耗过多
- 注释说明了当前对话存在内存中，断电即丢失，需要数据库持久化

### 第四步：数据库持久化对话上下文
- 使用SQLite作为数据库
- 进行了数据库模型自动迁移，包括Job、MetricLogV2、Agent、Message等模型
- 创建了LabeledMessage结构体用于消息存储
- 实现了messageHub，耦合同步API和异步持久化
- 提供了GetHistory、GetHistoryForFront、GetHistoryWithBudget等方法
- GetHistoryWithBudget方法实现了Token预算控制，根据Token消耗截断历史消息
- 实现了异步持久化机制，使用通道进行消息传递

### 第五步：优雅关闭服务
- 实现了优雅关闭HTTP服务的功能
- 监听系统信号量（Ctrl+C和SIGTERM），实现优雅关闭
- 在关闭前等待正在进行的请求完成
- 保证数据完整性和服务的稳定性

### 第六步：模板提示词系统
- 实现了模板提示词功能，以创建动作为例
- 使用pongo2模板引擎处理提示词模板
- 从Agent管理服务获取资产列表
- 渲染包含agents、fixed_actions、当前时间等上下文信息的提示词
- 计算提示词Token消耗，为后续的上下文管理提供预算控制

## 技术要点

### 依赖库
- LangChainGo: 用于连接LLM服务
- Gin: Web框架
- GORM: ORM库
- SQLite: 嵌入式数据库
- Viper: 配置管理
- Pongo2: 模板引擎

### 核心概念
- Token预算管理：控制对话历史长度，避免超出模型上下文限制
- 异步持久化：使用通道实现非阻塞的消息存储
- SSE流式推送：实现实时对话体验
- 对话上下文管理：维护用户对话历史

## 遇到的问题及解决方案

1. 依赖缺失问题：LangChainGo的二级依赖tiktoken-go未自动写入go.sum，通过手动执行`go get`命令解决
2. 数据库查询错误：在扫描序列化时出现"Field index out of range"错误，通过正确指定查询字段解决
3. 对话历史管理：通过Token预算控制实现智能历史截断

## 后续优化方向

1. 完善错误处理机制
2. 优化Token计算精度
3. 增强安全验证机制
4. 扩展更多提示词模板
5. 优化数据库查询性能