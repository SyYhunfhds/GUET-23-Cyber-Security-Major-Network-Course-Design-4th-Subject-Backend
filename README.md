## 自然语言~~驱动~~的~~运维监控~~平台
*原课题为`自然语言驱动的网络状态分析平台`*
### 技术栈
#### 后端
- Gin
#### 前端
- React
- Ant Design
- Echarts
*前端代码不包含在本仓库中, 因为前端不是本人负责的*
#### 其他依赖
- Sqlite：存储采集数据和配置数据
	- 碎碎念：项目一开始是奔着离线部署去的，所以也没用Kafka和Redis，但做到后面对接LLM时发现还是得联网😂
### 部署

#### 后端服务
```shell
go mod tidy
go run main.go
```
#### SNMP测试镜像
```sh
cd ./backend/docker
docker load -i snmp-image.tar
docker run -it my-ubuntu-snmp-cn:latest
```

### 文档导航
- [API文档](docs/api%E6%96%87%E6%A1%A3/api-v2.md)

### 已知问题
- 底层接口依赖加锁的单一`gosnmp`实例，导致看上去针对单设备的数据采集似乎是协程做的，但实际上是串行执行的
- 底层接口依赖加锁的单一`gosnmp`实例，导致一些采集协程因为没有争夺到CPU资源而被超时取消，测试的时候`GetCPUStat`接口就经常超时，前端的CPU利用率折线图也经常渲染不出来，因为数据一直为0
- 底层接口依赖加锁的单一`gosnmp`实例，加上采集协程固定一秒一次启动一系列新协程进行SNMP查询动作，即使后端服务已经停止，遗留在网络缓冲区中的SNMP请求有时也要花费半分钟才能全部清理完毕
	- （接上一个问题）后端服务重启间隙要至少等待一分钟，否则上一次关闭后遗留的SNMP请求会阻塞这一次启动时的首包探测，导致启动阻塞
	- （接上一个问题）由于采集协程实际上是抢占式执行的，如果服务比较卡，一些协程甚至要卡上好几分钟才能执行
- 项目没有根据ASN1类型编写类型转换用的辅助函数，导致底层接口有小概率断言失败中断进程
- 项目的异步架构使用基于通道信号的伪协程真串行初始化流程，导致本不相关的服务如果启动失败，都会中断整个进程
- Gin的HTTP服务运行在协程中，在采集协程过多时可能导致HTTP服务被错误挂起（前后端联调时发现多设备采集会百分百触发这个问题）
- 早期编写的SSE路由不使用`gin.H`对数据进行二次包装，导致前端不得不硬割字符串

### QA （回忆自验收现场）
#### 数据是仿真的？还是Wireshark抓出来的？
都不是，是用封装了身份信息的Gosnmp库直接给虚拟机发包的；其次SNMP v1和v2c都只能由SNMP Manager向SNMP Agent发送请求，由SNMP Agent返回数据，所以Wireshark甚至是专业不对口的。SNMP v3引入了`Trap`操作，可由SNMP Agent主动触发SNMP动作，但本项目无力顾及SNMP v3
#### AI用在了哪里？
对接的是GLM的`/chat`接口，并写了基于项目本身的Agent接口和配置扫描工具（没有实装，测试样例参见[modulize_test.go](backend/tests/ast-tech-verify/modulize_test.go)中的`TestScanV3`函数），但是接口比较少
#### RAG在哪里？
没有RAG，只是生成对话时会带上一个动态渲染资产列表和动作列表的[system prompt](backend/templates/prompts/tpl-task-create.md)；安全性也不稳定，更多取决于厂商的AI对齐训练效果

```go
func (cc *LLMChatController) renderPrompt() (prompt string, token int, err error) {  
    // cc.log.Infof("正在渲染系统提示词...")  
  
    agents, err := cc.agentMgrSvc.GetAgentList()  
    if err != nil {  
       return "", 0, err  
    }  
    // cc.log.Infof("已获取%d个agents信息", len(agents))  
  
    jsonBytes, err := json.Marshal(agents)  
    if err != nil {  
       return "", 0, err  
    }  
  
    fixedActions := cc.executor.AvailFixedCodes  
    cc.log.Infof("已获取%d个fixed_actions信息, 内容为:\n%v",  
       len(fixedActions), fixedActions)  
    // cc.log.Infof("模板渲染指针为: %#v", promptTpl)  
    renderedTpl, err := promptTpl.Execute(pongo2.Context{  
       "agents":        string(jsonBytes),  
       "fixed_actions": fixedActions,  
    })  
    if err != nil {  
       // cc.log.Errorf("系统提示词渲染失败: %v", err)  
       return "", 0, err  
    }  
    // cc.log.Infof("系统提示词已渲染, 词数: %d, 内容为%v", tokenizer.GetTokenCount(renderedTpl), renderedTpl)  
  
    return renderedTpl, tokenizer.GetTokenCount(renderedTpl), nil  
}
```

#### AI请求为什么这么慢？
网络问题，不可抗力因素
