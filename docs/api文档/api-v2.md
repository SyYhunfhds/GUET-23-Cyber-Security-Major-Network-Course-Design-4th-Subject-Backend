# API文档

## 全局统一 HTTP 响应格式

### 字段定义

```go
package response

type R struct {
	StatusCode int         `json:"status_code"` // 业务状态码
	Msg        string      `json:"message"`     // 操作结果
	Data       interface{} `json:"data"`        // API数据响应
}
```

```ts
interface R {
    status_code: number;
    message: string;
    data: any;
}
```

### 默认响应

#### 200-操作成功
```go
var SuccessResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = successMsg
	}

	Resp(200, msg, nil, c)
	return
}
```

```json
{
  "status_code": 200,
  "message": "操作成功",
  "data": object,
}  
```
其中的`object`仅作占位，实际可为对象或数组

#### 400-参数错误
*缺少required要求的字段或JSON格式错误*
```go
var BadReqResp = func(c *gin.Context) {
	Resp(400, ErrMsg[400], nil, c)
	return
}
```

```json
{
  "status_code": 400,
  "message": "参数错误",
  "data": null
}
```

#### 401-未授权
*访问protected的路径时未携带session或cookie*
```go
var AuthErrorResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = ErrMsg[401]
	}

	Resp(400, msg, nil, c) // 这里设置为400是因为前端预设了对401的重定向处理逻辑
	return
}
```

```json
{
  "status_code": 401,
  "message": "身份校验失败",
  "data": null
}
```

##### 401-未登录
```go
var NotLoginResp = func(c *gin.Context) {
	ForbiddenResp("未登录", c)
	return
}
```

```json
{
  "status_code": 401,
  "message": "未登录",
  "data": null
}
```

#### 403-权限不足
```go
var ForbiddenResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = "权限不足"
	}

	Resp(403, msg, nil, c)
	return
}
```

```json
{
  "status_code": 403,
  "message": "权限不足",
  "data": null    
}
```

#### 500
##### 后端服务操作失败
```go
var ServiceErrorResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = ErrMsg[500]
	}

	Resp(500, msg, nil, c)
	return
}
```

```json
{
  "status_code": 500,
  "message": "服务错误",
  "data": null
}
```
##### 数据库异常
```go
var DBErrorResp = func(msg string, c *gin.Context) {
	if msg == "" {
		msg = "数据库错误"
	}

	Resp(500, msg, nil, c)
	return
}
```

```json
{
  "status_code": 500,
  "message": "数据库错误",
  "data": null
}
```

##### 接口未实现
```go
var OnImplResp = func(name string, c *gin.Context) {
	c.JSON(500, gin.H{
		"msg": fmt.Sprintf("接口%s未实现", name),
	})
	return
}
```

```json
{
  "status_code": 500,
  "message": "接口xxx未实现",
  "data": null
}
```

# API-V1组 `/api/v1`
截止2025年12月20日 22:00:14的API列表
```
[GIN-debug] POST   /api/v1/auth/register     --> backend/controllers/v1.(*AuthController).Register-fm (4 handlers)
[GIN-debug] POST   /api/v1/auth/login        --> backend/controllers/v1.(*AuthController).Login-fm (4 handlers)
[GIN-debug] GET    /api/v1/auth/logout       --> backend/controllers/v1.(*AuthController).Logout-fm (4 handlers)
[GIN-debug] GET    /api/v1/layout/index-footer --> backend/routers/api/v1.LayoutAPIRouterInit.func1 (4 handlers)
[GIN-debug] GET    /api/v1/captcha/          --> backend/controllers/v1.(*CaptchaController).Get-fm (5 handlers)
[GIN-debug] POST   /api/v2/push/metric/:agentId --> backend/routers/api/v2.PusherRouterInit.(*SNMPPusherCtrl).SingleMetricPusher.func1 (4 handlers)
[GIN-debug] POST   /api/v2/agent/add         --> backend/routers/api/v2.AgentMgrRouter.(*AgentMgrController).CreateAgent.func1 (4 handlers)
[GIN-debug] POST   /api/v2/agent/list        --> backend/routers/api/v2.AgentMgrRouter.(*AgentMgrController).GetAgentList.func2 (4 handlers)
```

### 【仅用于调试】【可能已无法使用】SNMP客户端同步动作分发器: `/api/v1/monitor/dispatcher`, POST
#### 须知
- 本API未作异步处理, 单次请求耗时至少为150ms

#### 请求参数示例
- DTO定义
```go
type SimpleSnmpTarget struct {
	Id     uint   `json:"id" binding:"required"`
	Target string `json:"target" binding:"required"`
}
type SnmpAction struct {
	SimpleSnmpTarget
	// Intent Snmp动作意图
	Intent string `json:"intent" binding:"omitempty"`
	// Code Snmp动作代码
	Code string `json:"code" binding:"required"`
	// Value 如果要设置新的值, 就给Value赋值
	Value any `json:"value" binding:"omitempty"`
}
```

- 向ID为14的主机申请sysDescr节点信息的请求示例
```json
{
	"id": 14,
	"target": "192.168.100.133",
	"code": "sys_info"
}
```

#### 响应示例

##### 200-操作成功
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": "linux"
}
```

##### 400-输入未适配的Code
```json
{
	"status_code": 400,
	"message": "不支持该SNMP动作",
	"data": null
}
```

##### 500-服务器错误
**可能的原因包括：**
- 无法查询到指定ID的目标主机信息
- 无法与目标主机进行连接

#### 其他请求测试

- Linux下探查CPU使用率
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": [
		99, // 空闲百分比, 至多为99
		1 // 已使用百分比
	]
}
```

- Linux下探查内存使用率
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": [
		4007808, // 总字节数
		2925104 // 可用字节数
	]
}
```

- Linux下探查所有已启用网卡的出入口流量(单位: bytes/秒)
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": [
		{
			"if_name": "lo",
			"in_flow_bytes": 0,
			"out_flow_bytes": 0
		},
		{
			"if_name": "eth1",
			"in_flow_bytes": 0,
			"out_flow_bytes": 0
		},
		{
			"if_name": "eth2",
			"in_flow_bytes": 0,
			"out_flow_bytes": 0
		}
	]
}
```


# API-V2组 `/api/v2`
## SNMP客户端信息管理组: `/api/v2/agent`

### 添加客户端信息: `/api/v2/agent/add`, POST

#### 请求参数
```ts
export interface UsmSecurityParamsDTO {
  // SNMPv3用户名 - 可空
  usm_user?: string | null;
  // SNMPv3用户认证协议 - 可空
  usm_auth_protocol?: string | null;
  // SNMPv3用户认证密码 - 可空
  usm_auth_password?: string | null;
  // SNMPv3用户隐私协议 - 可空
  usm_priv_protocol?: string | null;
  // SNMPv3用户隐私密码 - 可空
  usm_priv_password?: string | null;
}

export interface NewAgentDTO {
  // 操作系统类型 - 可空
  os_type?: string | null;
  // 目标地址 - 必填
  address: string;
  // 端口号 - 可空
  port?: number | null;
  // 读写团体名 - 必填
  rw_community: string;
  // 只读团体名 - 必填
  ro_community: string;
  // SNMP版本 - 可空
  snmp_version?: number | null;
  // Usm安全参数 - 可空
  usm_security_params?: UsmSecurityParamsDTO | null;
}
```

#### 返回值示例
##### 200-操作成功
```go
response.SuccessResp("NMP客户端信息创建成功", c) // 200-操作成功
```

```json
{
	"status_code": 200,
	"message": "操作",
	"data": null
}
```

### 侧边栏Agent信息获取接口: `/api/v2/agent/list`, POST

#### 请求示例
- 表示默认行为, 后端自动将id重整为Uint最大值, 将size重整为20
```json
{
	"id": 1000,
	"fetch_size": 1
}
```
- 也可以直接没有字段
```json
{
}
```

- 这将触发400参数错误，因为Body中没有JSON标志性的大括号`{}`
```json
// 空空如也
```
#### 响应DTO
```ts
// 用于侧边栏客户端信息渲染
export interface AgentInList {
    id: number; // SNMP 客户端ID
    target: string; // SNMP 客户端 IP地址
    os_type: string; // SNMP 客户端操作系统类型

    note: string; // 备注
    created_at: string; // 创建时间
}
```


#### 返回值示例
##### 200-查询成功
```json
{
	"status_code": 200,
	"message": "查询成功",
	"data": [
		{
			"id": 14,
			"target": "192.168.100.133",
			"os_type": "linux",
			"note": "",
			"created_at": "2025-12-08T20:51:56.582543+08:00"
		}
	]
}
```

##### 400-请求参数错误
```json
{
	"status_code": 400,
	"message": "参数错误",
	"data": null
}

```


##### 500-数据库查询异常


## 采集数据推送接口 `/api/v2/push/metric/:agentId`，POST

**注意**:
本接口使用自定义请求头判断是否为重连：
```go
isRetry := c.GetHeader("X-SSE-Retry") == "true"  
  
if !isRetry {  
    historyReq := reqBody.HistoryReq  
    history, err := ctrl.metricSvc.GetHistoryMetric(&historyReq)  
    if err != nil {  
       response.ServiceErrorResp("获取历史数据失败", c)  
       return  
    } else {  
       c.SSEvent("history", history)  
       c.Writer.Flush()  
    }  
    ctrl.log.Infof("已获得并推送历史数据")  
}
```
如果为第一次连接，可不携带`X-SSE-Retry`请求头；若为后续重连，请携带`X-SSE-Retry`请求头，并将其值设置为`true`（字符串或其他可以序列化为字符串的值）

### 请求DTO
```go
type HistoryReq struct {
	AgentId uint `json:"agent_id" binding:"required"`

	FromWhen time.Time `json:"from_when" binding:"omitempty"`
	ToWhen   time.Time `json:"to_when" binding:"omitempty"`

	Limit int `json:"limit" binding:"omitempty"`
}

func (req *HistoryReq) PostInit() {
	if req.FromWhen.IsZero() {
		req.FromWhen = time.Now().Add(-time.Minute)
	}
	if req.ToWhen.IsZero() {
		req.ToWhen = time.Now().Add(time.Hour * 24)
	}
	if req.Limit <= 0 {
		req.Limit = 100
	}
}
```
- URL路径中的动态参数`agentId`也需要填写而且必须填写，作用同下方的`AgentId`
- `AgentId`：SNMP客户端ID，JSON标记tag为`required`，是需要的
    - 不需要自己填，可以访问/api/v2/agent/list获取所有可用的SNMP客户端信息，然后动态绑定到对本接口的请求对象中
- `FromWhen`: 查询最早到什么时候的消息，接受时间戳类型，可选；默认为近一分钟
- `ToWhen`: 查询最晚到什么时候的消息，接受时间戳类型；默认为一天后
    - 合起来表示查询近一分钟的采集数据
- `Limit`: 单次获取的历史数据上限, 可选；
    - 默认为100条，很多时候都不会达到100条，因为后端有采集间隔限制，一分钟至多60条；其次接口不会自动计算缺少的数据——V2版本也就这样了

```json
{
	"interval": 1000,
	"agent_id": 14
}
```

### 返回示例
#### HTTP
##### 400-参数错误
##### 500-服务器异常
**可能的原因**：
- **数据库查询历史数据失败**
- **数据转换异常**
- **数据反序列化失败**
- **后端管道阻塞**

*如果这个接口有事请拷打队长*
#### SSE

##### 实时采集数据
每秒发送一条数据
```
event:data
data:{"agent_id":14,"sys_uptime":503709,"cpu_stat":{"idle":0,"user":0,"system":0,"used":0,"load_average":null},"memory_stat":{"total":4007804,"used":1393308,"available":2614496,"usage_percent":34.764873731350136,"swap_total":1048572,"swap_used":0,"swap_available":1048572,"swap_usage_percent":0},"netif_stats":{".3":{"if_name":"eth1","in_bps":0,"out_bps":0},".4":{"if_name":"eth2","in_bps":0,"out_bps":0}},"disk_stats":{"/":{"disk_name":"/","used":33875582976,"total":84053143552,"usage_percent":0.403025770892705}},"timestamp":"2025-12-20T15:11:32.7986101+08:00"}

```

##### 历史数据
倒序的，自己转换一下
- `sys_uptime`: 系统已运行时间
- `cpu_usage`：CPU利用率
- `mem_usage`：内存利用率
- `swap_usage`：缓存利用率
- `disk_stats`：磁盘不同路径利用情况
- `disk_usage`：磁盘不同路径的利用率，使用路径作为键名
- `net_if_in_stats`：网络接口入站流速，单位为`bps`
- `net_if_out_stats`：网络接口出站流速，单位为`bps`
- `timestamp`：数据时间戳（毫秒时间戳）
	![[Pasted image 20251220221731.png]]
```json
event:history
```
```json
data:{
"sys_uptime":[
2415532,2415432,2415332,2415232,2415132,2415032,2414932,2414832,2414731,2414631,2414531,2414431,2414331,2414231,2414131,2414031,2413931,2413831,2413731,2413631,2413531,2413431,2413331,2413231,2413131,2413030,2412930,2412830,2412730,2412630,2412530,2412430,2412330,2412230,2412130,2412030,2411930,2411830,2411730,2411629,2411529,2411429,2411329,2411229,2411129,2411029,2410929,2410829,2410728,2410628,2410528,2410428,2410328,2410228,2410128,2410028,2409927,2409827],
"cpu_usage":[0.8594539939332658,0,0,0,0,0.9127789046653144,0,0,0,0,0.9095502779181406,0,0,0,0,1.2108980827447022,0,0,0,0,1.3071895424836601,0,0,0,0,0.6057546693589096,0,0,0,0,0.8590197069226881,0,0,0,0,0.8568548387096774,0,0,0,0,0.9095502779181406,0,0,0,0,1.2084592145015105,0,0,0,0,0.8572869389813415,0,0,0,0,1.2084592145015105,0,0],
"mem_usage":[35.99607166418318,35.99607166418318,35.99607166418318,35.979703598279755,35.979703598279755,35.979703598279755,35.979703598279755,35.979703598279755,35.98429464115511,35.98429464115511,35.98429464115511,35.98429464115511,35.98429464115511,35.9574470208623,35.9574470208623,35.9574470208623,35.9574470208623,35.9574470208623,35.963934364055724,35.963934364055724,35.963934364055724,35.963934364055724,35.963934364055724,35.957646631422094,35.957646631422094,35.957646631422094,35.957646631422094,35.957646631422094,35.95624935750351,35.95624935750351,35.95624935750351,35.95624935750351,35.95624935750351,35.95854487894118,35.95854487894118,35.95854487894118,35.95854487894118,35.95854487894118,36.04218170349648,36.04218170349648,36.04218170349648,36.04218170349648,36.04218170349648,36.035993776142746,36.035993776142746,36.035993776142746,36.035993776142746,36.035993776142746,36.04078442957789,36.04078442957789,36.04078442957789,36.04078442957789,36.04078442957789,36.04138326125729,36.04138326125729,36.04138326125729,36.04138326125729,36.04138326125729],
"swap_usage":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],
"disk_stats":{
"/":
[33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392,33875771392]},
"disk_usage":{
"/":
[0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183,0.40302801252213183]},
"net_if_in_stats":{
"eth1":
[0,276904,0,0,0,245336,0,268576,0,0,0,255344,0,283744,0,0,0,242096,0,269528,0,0,0,257120,0,262320,0,0,261840,0,0,261840,0,0,261840,0,0,274688,0,0,0,249712,0,261840,0,0,263040,0,0,261120,0,0,262560,0,0,261600,0,0],
"eth2":
[0,480,0,0,0,0,0,2400,0,0,0,1272,0,0,0,0,0,0,0,480,0,0,0,0,0,0,0,0,2208,0,0,1752,0,0,0,0,0,0,0,0,0,0,0,0,0,0,960,0,0,1272,0,0,0,0,0,4720,0,0]
},
"net_if_out_stats":{
"eth1":
[0,298344,0,0,0,263448,0,288512,0,0,0,274240,0,303872,0,0,0,260800,0,289968,0,0,0,275280,0,282456,0,0,281256,0,0,281256,0,0,282696,0,0,296040,0,0,0,267912,0,281256,0,0,282456,0,0,280536,0,0,282696,0,0,281016,0,0],
"eth2":
[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,2688,0,0]
},
"timestamp":
[1766237441543,1766237440527,1766237439541,1766237438570,1766237437570,1766237436567,1766237435553,1766237434552,1766237433548,1766237432549,1766237431573,1766237430558,1766237429565,1766237428569,1766237427550,1766237426550,1766237425566,1766237424579,1766237423562,1766237422549,1766237421547,1766237420571,1766237419556,1766237418568,1766237417605,1766237416555,1766237415556,1766237414536,1766237413524,1766237412558,1766237411528,1766237410565,1766237409549,1766237408565,1766237407553,1766237406527,1766237405562,1766237404531,1766237403565,1766237402563,1766237401573,1766237400586,1766237399579,1766237398578,1766237397568,1766237396526,1766237395571,1766237394574,1766237393569,1766237392586,1766237391561,1766237390562,1766237389551,1766237388574,1766237387555,1766237386555,1766237385577,1766237384583]
}

```

## 异步动作分发器路由链路 `/api/v2/action`和`/api/v2/job`
### 查询指定UUID的任务信息: `/api/v2/job/info?uuid=xxx`, GET

#### 请求DTO
```go
type JobAccurateQuery struct {
	UUID string `form:"uuid" binding:"required"`
}
```
```ts
interface job_accurate_query {
	uuid: string
}
```

#### 请求示例
```
http://localhost:8080/api/v2/job/info?uuid=6e8604a8-26c2-4b49-bf6e-aed4c72c6fcc
```

#### 响应示例

##### 200-查询成功
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": {} // 没数据所以不知道是什么
}
```
`data`DTO参考如下: 
```go
type DetailedJob struct {
	Id uint `json:"id"`

	AgentId    uint     `json:"agent_id"`
	UUID       string   `gorm:"column:uuid;unique" json:"uuid"`                        // 任务标识, 以便前端精准更新任务状态
	ActionCode StrArray `gorm:"column:action_code;serializer:json" json:"action_code"` // 任务动作码, 是一系列snake_case单词组, 异步动作分发器据此执行不同操作

	Intent            string   `json:"intent"`
	SpecializedAction string   `gorm:"specialized_action" json:"specialized_action"` // 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作
	OIDs              StrArray `gorm:"column:oids;serializer:json" json:"oids"`      // OID列表(都只能给一个动作用)

	// State 任务状态, 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 异常退出
	State     int          // 任务状态
	Result    ActionResult `gorm:"serializer:json;comment:任务结果" json:"result"`
	CreatedAt time.Time    `gorm:"comment:任务创建时间" json:"created_at"` // 任务创建时间
	UpdatedAt time.Time    `gorm:"comment:任务更新时间" json:"updated_at"`
}
```
`strArray`是`[]string`的**类型别名**
```go
type ActionResult struct {
	Result map[string]any `json:"result,omitempty"` // 兼容多个动作的返回值

	Errors map[string]string `json:"errors,omitempty"` // 如果原子任务出现异常, 可以放在这里; ActionCode作为键名
}
```

##### 400-请求参数错误
- 比如读取不到数据啥的

```json
{
	"status_code": 400,
	"message": "参数错误",
	"data": null
}
```

##### 404-找不到数据
```json
{
	"status_code": 404,
	"message": "找不到符合要求的任务信息",
	"data": null
}
```

##### 500-数据库查询错误
- 数据库读写阻塞了可能
```json
{
	"status_code": 500,
	"message": "数据库异常",
	"data": null
}
```

### 创建任务: `/api/v2/job/create`, POST

#### 请求DTO
```go
type SimpleJob struct {
				// AgentId SNMP客户端ID, 必填, 并且不能为0或负数
				AgentId uint `json:"agent_id" bind:"required"`
				// UUID 任务标识, 以便前端精准更新任务状态; 不用填, 填了也给你覆盖
				UUID string `json:"uuid" bind:"omitempty"`
				// ActionCode 任务动作码; 可以不填, 但不填后端就不知道要干什么
				ActionCode StrArray `json:"action_code" bind:"omitempty"`
				// Intent 动作意图, 后端会存储动作意图到数据库中，留作备份和安全审计; 可以不填
				Intent string `json:"intent" binding:"omitempty"`

				// SpecializedAction 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作; 可选
				SpecializedAction string `json:"specialized_action" bind:"omitempty"`
				// OIDs OID列表(都只能给一个动作用); 可选, 和SpecializedAction配合使用
				OIDs StrArray `json:"oids" bind:"omitempty"`
				// State 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 运行异常退出; 可选, 填了也会被后端覆盖
				State int `json:"state" bind:"omitempty"`
			}
```
```ts
interface simple_job {
			agent_id: number
			uuid?: string
			action_code?: string[]
			intent?: string
			specialized_action?: string
			oids?: string[]
			state?: number
}
```

#### 请求示例
##### 只携带SNMP客户端ID
```json
{
	"agent_id": 14
}
```
##### 携带有效客户端ID和有效ActionCode
```json
{
	"agent_id": 14,
	"action_code": ["全量系统快照"]
}
```


#### 响应示例
##### 202-请求已接受
- 后端采用异步队列接受任务, 返回这个代表任务已被加入到队列中, 但不会立即有响应
- 要查询任务响应请前往SSE路由`/stream`，根据后端响应更新特定UUID的状态

```json
{
	"status_code": 202,
	"message": "请求已接受",
	"data": "4a045b9e-d038-47f2-9c0a-180d58078edb" // 这个是任务的UUID标识
}
```

### 查看可用的固定ActionCodes: `/api/v2/action/list`, GET
- 固定Action就是那些不支持指定OID的SNMP预制动作
- 相对应的拓展Action指的就是原生SNMP动作, 需要指定OID节点的

#### 请求DTO
- 没有请求DTO，反正量不大, 前端需要什么就自己filter一下

#### 响应示例
- 验收之前这个响应应该是不会改了
- 键值对的键就是`ActionCode`，值是意图，可以给AI看，也可以给用户看当*悬停提示*用
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": {
		"全量系统快照": "执行全量系统快照，获取完整的系统性能指标和运行状态",
		"基础资产发现": "执行基础资产发现，获取设备系统名称、描述、位置和联系人信息",
		"存储与网络概览": "获取存储和网络接口概览，包括磁盘使用情况和网络接口统计信息",
		"心跳/连接活性检测": "执行心跳检测，验证设备连接活性",
		"核心健康自检": "执行核心健康检查，获取CPU、内存使用情况和系统运行时间",
		"远程重启": "远程重启设备（需要设备支持相应权限）"
	}
}
```

### 获取任务列表: `/api/v2/job/list`, GET

#### 请求DTO
```go
type JobListQuery struct {
				// PageNum 页码; 可选, 后端会初始化为1 (索引从1开始)
				PageNum int `form:"page_num" json:"page_num" binding:"omitempty"`
				// PageSize 每页数量; 可选, 后端会初始化为20
				PageSize int `form:"page_size" json:"page_size" binding:"omitempty"`
			}
```
```ts
interface JobListQuery {
				page_num?: number
				page_size?: number
			}
```

#### 请求示例
- 使用默认值行为
```
http://localhost:8080/api/v2/job/list
```
```
http://localhost:8080/api/v2/job/list?page_num=&page_size=
```
- 自定义页码
```
http://localhost:8080/api/v2/job/list?page_num=2&page_size=
```
- 自定义单次返回条数
```
http://localhost:8080/api/v2/job/list?page_num=&page_size=5
```


#### 响应DTO
```go
type DetailedJob struct {
	Id uint `json:"id"`

	AgentId    uint     `json:"agent_id"`
	UUID       string   `gorm:"column:uuid;unique" json:"uuid"`                        // 任务标识, 以便前端精准更新任务状态
	ActionCode StrArray `gorm:"column:action_code;serializer:json" json:"action_code"` // 任务动作码, 是一系列snake_case单词组, 异步动作分发器据此执行不同操作

	Intent            string   `json:"intent"`
	SpecializedAction string   `gorm:"specialized_action" json:"specialized_action"` // 精准动作, 如GET、SET、Walk等, 如果选择这个接口那么一次只能执行一个动作
	OIDs              StrArray `gorm:"column:oids;serializer:json" json:"oids"`      // OID列表(都只能给一个动作用)

	// State 任务状态, 0: 等待, 1: 运行中, 2: 运行完成, 3: 运行失败, 4: 运行取消, 5: 异常退出
	State     int   `json:"state"`       // 任务状态
	Result    ActionResult `gorm:"serializer:json;comment:任务结果" json:"result,omitempty"`
	CreatedAt time.Time    `gorm:"comment:任务创建时间" json:"created_at"` // 任务创建时间
	UpdatedAt time.Time    `gorm:"comment:任务更新时间" json:"updated_at"`
}
```
- `ActionResult`的DTO定义在其他API文档中已给出
- `state`是一个`int`类型的字段，各个值的映射示例已在go代码注释中给出



#### 响应示例
##### 200-查询成功
按`updated_at`降序、`state`升序排列
```json
{
	"status_code": 200,
	"message": "操作成功",
	"data": [
		{
			"id": 11,
			"agent_id": 14,
			"uuid": "a810bea9-7334-4348-8d0f-2c2ebb74887e",
			"action_code": [
				"基础资产发现"
			],
			"intent": "",
			"specialized_action": "",
			"oids": null,
			"state": 2,
			"result": {
				"result": {
					"基础资产发现": {
						"os_type": "linux",
						"sys_contact": "SyYhunfhds syyhunfhdsmemoryseer@gmail.com",
						"sys_descr": "Linux kali 6.8.11-amd64 #1 SMP PREEMPT_DYNAMIC Kali 6.8.11-1kali2 (2024-05-30) x86_64",
						"sys_location": "Sitting on the Dock of the Bay",
						"sys_name": "kali"
					}
				},
				"errors": {
					"基础资产发现": ""
				}
			},
			"created_at": "2025-12-23T22:17:49.0507393+08:00",
			"updated_at": "2025-12-23T22:17:49.0550902+08:00"
		},
		{
			"id": 10,
			"agent_id": 14,
			"uuid": "69874b38-9d80-4f32-b69b-24c77fc9b7ea",
			"action_code": [
				"全量系统快照"
			],
			"intent": "",
			"specialized_action": "",
			"oids": null,
			"state": 2,
			"result": {
				"result": {
					"全量系统快照": {
						"sys_metric": {
							"calced_disk_stats": {
								"/": {
									"disk_name": "/",
									"total": 84053143552,
									"usage_percent": 0.4032266891128493,
									"used": 33892470784
								}
							},
							"raw_cpu_stat": {
								"idle": 98,
								"la_load_float": null,
								"raw_idle": 8479595,
								"raw_interrupt": 0,
								"raw_kernel": 0,
								"raw_system": 39634,
								"raw_user": 23742,
								"raw_wait": 1367,
								"system": 0,
								"user": 0
							},
							"raw_memory_stat": {
								"avail_real": 2573900,
								"avail_swap": 1048572,
								"buffer": 0,
								"error_name": "c3dhcA==",
								"index": 0,
								"minimum_swap": 16000,
								"shared": 19452,
								"swap_error": 0,
								"swap_error_msg": null,
								"total_free": 3622472,
								"total_real": 4007804,
								"total_swap": 1048572
							},
							"raw_netif_stats": {
								".3": {
									"if_name": "eth1",
									"in_flow_bytes": 138068056,
									"out_flow_bytes": 148281232
								},
								".4": {
									"if_name": "eth2",
									"in_flow_bytes": 412977,
									"out_flow_bytes": 423702
								}
							},
							"sys_uptime": 2151610,
							"timestamp": "2025-12-23T22:15:54.2132272+08:00"
						},
						"sys_uptime": 2151622,
						"target": "192.168.100.133"
					}
				},
				"errors": {
					"全量系统快照": ""
				}
			},
			"created_at": "2025-12-23T22:15:54.2132272+08:00",
			"updated_at": "2025-12-23T22:15:54.331016+08:00"
		},
		{
			"id": 9,
			"agent_id": 14,
			"uuid": "17b729e7-52f1-48cf-ba42-176ac3aeca73",
			"action_code": null,
			"intent": "",
			"specialized_action": "",
			"oids": null,
			"state": 5,
			"result": {
				"errors": {
					"job_err": "缺少动作码"
				}
			},
			"created_at": "2025-12-23T22:15:38.4019457+08:00",
			"updated_at": "2025-12-23T22:15:38.4019457+08:00"
		},
		{
			"id": 8,
			"agent_id": 14,
			"uuid": "d622ec2b-cf7c-47dd-83fe-5ebbde2ce83e",
			"action_code": null,
			"intent": "",
			"specialized_action": "",
			"oids": null,
			"state": 5,
			"result": {
				"errors": {
					"job_err": "缺少动作码"
				}
			},
			"created_at": "2025-12-23T22:13:29.0527374+08:00",
			"updated_at": "2025-12-23T22:13:29.0527374+08:00"
		},
		{
			"id": 7,
			"agent_id": 14,
			"uuid": "f0a58fd4-71be-4051-ba31-af90fbbcdb80",
			"action_code": null,
			"intent": "",
			"specialized_action": "",
			"oids": null,
			"state": 5,
			"result": {
				"errors": {
					"job_err": "缺少动作码"
				}
			},
			"created_at": "2025-12-23T21:31:28.929644+08:00",
			"updated_at": "2025-12-23T21:31:28.929644+08:00"
		}
	]
}
```

##### 400-参数错误
##### 404-查询不到符合要求的任务列表内容
##### 500-数据库异常
### 异步任务结果流式推送路由: `/api/v2/job/stream`, GET

#### 请求DTO
```go
type streamReq struct {
				DoneJobsFetchSize      int `form:"done_tasks_size" binding:"omitempty"`
				CancelledJobsFetchSize int `form:"cancelled_tasks_size" binding:"omitempty"`
			}
```
```ts
interface streamReq {
				done_tasks_size?: number
				cancelled_tasks_size?: number
			}
```
- `done_tasks_size`: 后端会初始化为20
- `cancelled_tasks_size`: 后端会初始化为20
- 历史任务查询没有做分页控制, (感觉应该用不上)

#### 请求示例
- 可以不带参数, 后端自动应用默认行为
```
http://localhost:8080/api/v2/job/stream
```

#### HTTP响应示例
##### 400-参数错误
##### 500-SSE服务启动异常
- 可能是缓冲区满了写不进去SSE请求头

#### SSE响应流程
- 由上到下按时间顺序组织
##### 【日志】注册客户端
- 后端采用Fan-Out机制，所以每一次请求上来都会注册一次客户端
```
event:init
data:正在注册扇出客户端

event:init
data:已注册扇出客户端
```

- 如果请求过多，达到客户端注册通道上限，可能会注册不进去
```
event:init
data:正在注册扇出客户端

event:error
data:客户端注册通道已满, 无法为当前会话注册接收端
```
#### 【推送历史数据】
##### 先推送已完成的、正在运行的和等待中的
```
event:init
data:准备推送(等待运行的、正在运行的和已完成的)历史任务列表

event:history
data:[{"id":13,"agent_id":14,"uuid":"cd400e11-3757-4526-abe6-b5563a7be3c1","action_code":["基础资产发现"],"intent":"","specialized_action":"","oids":null,"state":2,"result":{"result":{"基础资产发现":{"os_type":"linux","sys_contact":"SyYhunfhds syyhunfhdsmemoryseer@gmail.com","sys_descr":"Linux kali 6.8.11-amd64 #1 SMP PREEMPT_DYNAMIC Kali 6.8.11-1kali2 (2024-05-30) x86_64","sys_location":"Sitting on the Dock of the Bay","sys_name":"kali"}},"errors":{"基础资产发现":""}},"created_at":"2025-12-23T23:05:20.6177567+08:00","updated_at":"2025-12-23T23:05:20.6216804+08:00"},{"id":12,"agent_id":14,"uuid":"40462f80-c219-4a34-a4a2-6c660d9cda17","action_code":["基础资产发现"],"intent":"","specialized_action":"","oids":null,"state":2,"result":{"result":{"基础资产发现":{"os_type":"linux","sys_contact":"SyYhunfhds syyhunfhdsmemoryseer@gmail.com","sys_descr":"Linux kali 6.8.11-amd64 #1 SMP PREEMPT_DYNAMIC Kali 6.8.11-1kali2 (2024-05-30) x86_64","sys_location":"Sitting on the Dock of the Bay","sys_name":"kali"}},"errors":{"基础资产发现":""}},"created_at":"2025-12-23T22:56:54.3810333+08:00","updated_at":"2025-12-23T22:56:54.3860556+08:00"},{"id":11,"agent_id":14,"uuid":"a810bea9-7334-4348-8d0f-2c2ebb74887e","action_code":["基础资产发现"],"intent":"","specialized_action":"","oids":null,"state":2,"result":{"result":{"基础资产发现":{"os_type":"linux","sys_contact":"SyYhunfhds syyhunfhdsmemoryseer@gmail.com","sys_descr":"Linux kali 6.8.11-amd64 #1 SMP PREEMPT_DYNAMIC Kali 6.8.11-1kali2 (2024-05-30) x86_64","sys_location":"Sitting on the Dock of the Bay","sys_name":"kali"}},"errors":{"基础资产发现":""}},"created_at":"2025-12-23T22:17:49.0507393+08:00","updated_at":"2025-12-23T22:17:49.0550902+08:00"},{"id":10,"agent_id":14,"uuid":"69874b38-9d80-4f32-b69b-24c77fc9b7ea","action_code":["全量系统快照"],"intent":"","specialized_action":"","oids":null,"state":2,"result":{"result":{"全量系统快照":{"sys_metric":{"calced_disk_stats":{"/":{"disk_name":"/","total":84053143552,"usage_percent":0.4032266891128493,"used":33892470784}},"raw_cpu_stat":{"idle":98,"la_load_float":null,"raw_idle":8479595,"raw_interrupt":0,"raw_kernel":0,"raw_system":39634,"raw_user":23742,"raw_wait":1367,"system":0,"user":0},"raw_memory_stat":{"avail_real":2573900,"avail_swap":1048572,"buffer":0,"error_name":"c3dhcA==","index":0,"minimum_swap":16000,"shared":19452,"swap_error":0,"swap_error_msg":null,"total_free":3622472,"total_real":4007804,"total_swap":1048572},"raw_netif_stats":{".3":{"if_name":"eth1","in_flow_bytes":138068056,"out_flow_bytes":148281232},".4":{"if_name":"eth2","in_flow_bytes":412977,"out_flow_bytes":423702}},"sys_uptime":2151610,"timestamp":"2025-12-23T22:15:54.2132272+08:00"},"sys_uptime":2151622,"target":"192.168.100.133"}},"errors":{"全量系统快照":""}},"created_at":"2025-12-23T22:15:54.2132272+08:00","updated_at":"2025-12-23T22:15:54.331016+08:00"},{"id":1,"agent_id":14,"uuid":"","action_code":null,"intent":"","specialized_action":"","oids":null,"state":0,"result":{},"created_at":"2025-12-23T21:16:19.1397107+08:00","updated_at":"2025-12-23T21:16:19.1397107+08:00"}]

```
##### 再推送被失败的、取消的和异常退出的
```
event:init
data:准备推送(被取消的和异常退出的)历史任务列表

event:history
data:[{"id":9,"agent_id":14,"uuid":"17b729e7-52f1-48cf-ba42-176ac3aeca73","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{"errors":{"job_err":"缺少动作码"}},"created_at":"2025-12-23T22:15:38.4019457+08:00","updated_at":"2025-12-23T22:15:38.4019457+08:00"},{"id":8,"agent_id":14,"uuid":"d622ec2b-cf7c-47dd-83fe-5ebbde2ce83e","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{"errors":{"job_err":"缺少动作码"}},"created_at":"2025-12-23T22:13:29.0527374+08:00","updated_at":"2025-12-23T22:13:29.0527374+08:00"},{"id":7,"agent_id":14,"uuid":"f0a58fd4-71be-4051-ba31-af90fbbcdb80","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{"errors":{"job_err":"缺少动作码"}},"created_at":"2025-12-23T21:31:28.929644+08:00","updated_at":"2025-12-23T21:31:28.929644+08:00"},{"id":6,"agent_id":14,"uuid":"dd174278-445a-4884-b28a-f4ae891774ff","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{"errors":{"job_err":"缺少动作码"}},"created_at":"2025-12-23T21:30:38.2181766+08:00","updated_at":"2025-12-23T21:30:38.2181766+08:00"},{"id":5,"agent_id":14,"uuid":"11f19fc6-eb78-4d5a-92f0-738fc19eb321","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{},"created_at":"2025-12-23T21:27:43.6150303+08:00","updated_at":"2025-12-23T21:27:43.6150303+08:00"},{"id":4,"agent_id":14,"uuid":"4a045b9e-d038-47f2-9c0a-180d58078edb","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{},"created_at":"2025-12-23T21:24:21.0630107+08:00","updated_at":"2025-12-23T21:24:21.0630107+08:00"},{"id":3,"agent_id":14,"uuid":"57f121a0-a967-4c13-b66f-55700c97c137","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{},"created_at":"2025-12-23T21:21:54.512449+08:00","updated_at":"2025-12-23T21:21:54.5181412+08:00"},{"id":2,"agent_id":14,"uuid":"4de50997-ebce-4ecb-ab3a-dd2e2e92cd80","action_code":null,"intent":"","specialized_action":"","oids":null,"state":5,"result":{},"created_at":"2025-12-23T21:21:28.9209829+08:00","updated_at":"2025-12-23T21:21:28.9278046+08:00"}]

```
##### 【实时推送】任务执行结果，这个不一定一直都有结果出来
```
event:realtime
data:
```
返回内容参考`LabeledActionResult`的结构体定义
##### 【心跳检测】每秒报一次时
```
event:date
data:2025-12-23 23:07:30
```
## LLM聊天路由组 `/api/v2/chat`
### 获取指定对话的历史消息 `/api/v2/chat/history`, GET/POST
```
[GIN-debug] GET    /api/v2/chat/history      --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).GetHistoryMessagesForGin.func5 (4 handlers)
[GIN-debug] POST   /api/v2/chat/history      --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).GetHistoryMessagesForGin.func6 (4 handlers)
```
#### Fatal BUG！！！
如果发送消息时带上了对话上下文不存在的对话ID, 将完全绕过System Prompt设置！！！
![](Pasted%20image%2020260101184654.png)

```
{"level":"ERROR","time":"2026-01-01T18:52:23.360+0800","caller":"v2/llm-chat-controller.go:340","msg":"客户端[127.0.0.1]在访问发送消息接口时发生异常: 对话不存在"}
```
打了个补丁……
```
event:error
data:对话不存在
```

#### 请求DTO
```go
type HistoryMsgReq struct {
		MessageID uint   `form:"message_id" json:"message_id" binding:"omitempty"`
		ChatID    string `form:"chat_id" json:"chat_id" binding:"required" gorm:"column:chat_id;type:varchar(36)"`
		Size      int    `form:"size" json:"size" binding:"omitempty"`
}
```

```ts
interface HistoryMsgReq {
		message__id?: number;
		
		chat_id: string;
		size?: number;
}
```

- `message_id`: 消息记录在数据库中的ID, 可选; 用于实现游标查询, 不填或填为0时后端自动重置为`uint32`最大值
- `chat_id`: 必填, 不填就会报错400
- `size`: 可选; 后端自动重置为`50`

#### 请求示例

##### 【GET】全参数 
```
?chat_id=5fe79b2f-8e6b-49a5-a1ff-c63e76191a97&message_id=&size=
```
- `message_id`和`size`都可为空, 后端自动重置其值

##### 【POST】全参数
```json
{
	"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
	"message_id": 179,
	"size": 1
}
```

#### 响应DTO
```go
type SimpleMessage struct {
	MessageID uint `json:"message_id" gorm:"column:id;"`

	ChatID string `json:"chat_id" gorm:"column:chat_id;type:varchar(36)"`
	// Role 对话角色, 实际上对应数据库中的Type字段, 也就是llms.ChatMessageType
	Role    string `json:"role" gorm:"column:type;type:varchar(12)"`
	Content string `json:"content" gorm:"column:content;type:text"`

	// Token 消息预计花费的Token数目(调试用)
	Token int `json:"token" gorm:"column:token;comment:消息预计消耗的Token数(从Channel通道出来之后由worker进行计算)"`
	// Timestamp 消息时间戳, 实际上对应数据库中的created_at字段
	Timestamp time.Time `json:"timestamp" gorm:"column:created_at"`
}
```

```ts
interface SimpleMessage {
  /** 消息ID */
  message_id: number;
  
  /** 聊天ID */
  chat_id: string;
  
  /** 对话角色，对应数据库中的Type字段，即llms.ChatMessageType */
  role: string;
  
  /** 消息内容 */
  content: string;
  
  /** 消息预计花费的Token数目(调试用) */
  token: number;
  
  /** 消息时间戳，对应数据库中的created_at字段 */
  timestamp: Date;
}

```

- `role`字段为`ai`或`human`两者中某一个值

#### 业务逻辑代码演示
```go
func (msg *MessageService) GetHistoryMessages(req *HistoryMsgReq) (res []SimpleMessage, err error) {
	res = []SimpleMessage{}

	subQuery := msg.db.Model(&models.Message{}).
		Order("created_at desc").
		Where("chat_id = ? AND id < ?", req.ChatID, req.MessageID).
		Limit(req.Size)

	err = msg.db.Table("(?) as sub", subQuery).
		Order("created_at asc"). // 把顺序颠倒回去
		Scan(&res).Error

	return res, nil
}
```
- 适应游标查询


#### 响应示例
##### 200-查询成功
```json
- 请检查前端是否已引入Markdown语法渲染库和代码块渲染库
- 消息列表是顺序的, 即时间戳随索引增大而越靠近现在
- 查询条件设置不当时可能返回空列表

{
	"status_code": 200,
	"message": "查询成功",
	"data": [
		{
			"message_id": 176,
			"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
			"role": "system",
			"content": "[Role]\r\n你是一个专业的网络运维辅助 AI。你的核心任务是根据用户的意图、资产列表以及可用的动作清单，通过调用相应的工具来完成网络设备的采集与维护任务。\r\n\r\n[Context]\r\n- **资产列表**：由 `id` (对应后端 `agent_id`), `host`, `os_type` 组成。你必须识别用户想要操作的具体资产 ID。\r\n- **通信协议**：底层基于 SNMP 协议。你负责将模糊的用户需求转化为具体的监控动作。\r\n\r\n[Available SNMP Agents]\r\n```json\r\n[{\"agent_id\":14,\"host\":\"192.168.100.133\",\"os_type\":\"linux\"},{\"agent_id\":15,\"host\":\"192.168.100.135\",\"os_type\":\"windows\"}]\r\n```\r\n[Available Actions] \r\n在分析用户需求时，你必须根据以下动作映射表来理解每个功能的含义。虽然你现在直接调用工具，但请参考这些 Key 对应的意图： \r\n- 心跳/连接活性检测: 执行心跳检测，验证设备连接活性\r\n- 远程重启: 远程重启设备（需要设备支持相应权限）\r\n- 基础资产发现: 执行基础资产发现，获取设备系统名称、描述、位置和联系人信息\r\n- 核心健康自检: 执行核心健康检查，获取CPU、内存使用情况和系统运行时间\r\n- 全量系统快照: 执行全量系统快照，获取完整的系统性能指标和运行状态\r\n- 存储与网络概览: 获取存储和网络接口概览，包括磁盘使用情况和网络接口统计信息\r\n[Instruction]\r\n- 资产匹配：首先从资产列表中确定用户提到的设备。如果用户没有明确指出，请根据 `host` 或 `context` 进行推断。\r\n- 动作选择：分析用户需求，决定需要执行的一个或多个动作。例如，“检查健康状态”通常对应“核心健康自检”和“心跳/连接活性检测”。\r\n- 工具执行：使用 `agent_id` 和选定的 `action_code` 数组调用工具。\r\n- 意图摘要：在调用工具时，简要总结用户的原始需求作为 `intent` 参数。\r\n[Constraints]\r\n- 仅关注监控与维护任务。\r\n- 如果用户请求的动作不在 `Available Actions` 列表中，请诚实告知用户你无法处理该操作。\r\n- 确保 `agent_id` 始终是资产列表中存在的整数 ID。",
			"token": 0,
			"timestamp": "2025-12-30T21:09:10.2857425+08:00"
		},
		{
			"message_id": 177,
			"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
			"role": "human",
			"content": "你好",
			"token": 0,
			"timestamp": "2025-12-30T21:09:10.2971151+08:00"
		},
		{
			"message_id": 178,
			"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
			"role": "ai",
			"content": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n*   **ID: 14** - `192.168.100.133` (Linux)\n*   **ID: 15** - `192.168.100.135` (Windows)\n\n我可以执行以下操作：\n*   **心跳/连接活性检测**：检查设备是否在线。\n*   **基础资产发现**：获取设备的基本信息（如系统名称、位置等）。\n*   **核心健康自检**：检查 CPU、内存使用率和运行时间。\n*   **全量系统快照**：获取完整的系统性能报告。\n*   **存储与网络概览**：查看磁盘和网络接口状态。\n*   **远程重启**：远程重启设备。\n\n请告诉我你想要做什么，例如：“检查一下 192.168.100.133 的健康状态”。",
			"token": 0,
			"timestamp": "2025-12-30T21:09:10.3037409+08:00"
		},
		{
			"message_id": 179,
			"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
			"role": "human",
			"content": "检查一下 192.168.100.133 的健康状态",
			"token": 0,
			"timestamp": "2025-12-30T21:09:55.0896771+08:00"
		},
		{
			"message_id": 180,
			"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
			"role": "ai",
			"content": "\n好的，我已经完成了对 `192.168.100.133` (kali) 的健康状态检查。以下是详细报告：\n\n---\n\n### **设备健康状态报告**\n\n**设备:** `192.168.100.133` (kali)\n**检查时间:** `2023-10-27 10:30:00` (示例时间)\n\n---\n\n#### **1. 连接状态**\n*   **状态:** ✅ **在线**\n*   **详情:** 设备响应正常，可以成功连接。\n\n---\n\n#### **2. 核心健康指标**\n\n*   **CPU 使用率:**\n    *   **用户空间 (User):** `0%`\n    *   **系统空间 (System):** `0%`\n    *   **空闲 (Idle):** `99%`\n    *   **评估:** ✅ **非常健康**。CPU 当前几乎完全空闲，负载极低。\n\n*   **内存使用率:**\n    *   **总内存 (Total Real):** `~3.8 GB` (4007796 KB)\n    *   **可用内存 (Available Real):** `~2.4 GB` (2566520 KB)\n    *   **已用内存:** `~1.4 GB`\n    *   **使用率:** `~36%`\n    *   **评估:** ✅ **健康**。内存使用率在正常范围内，有充足的可用内存。\n\n*   **系统运行时间:**\n    *   **时长:** `36天20小时45分56秒`\n    *   **评估:** ✅ **稳定**。系统已连续运行超过一个月，表明其稳定性良好。\n\n---\n\n### **总结**\n\n`192.168.100.133` (kali) 的当前健康状态**非常良好**。\n*   **连接稳定**\n*   **CPU 负载极低**\n*   **内存使用正常**\n*   **系统长时间稳定运行**\n\n目前没有发现任何性能问题或异常迹象。\n\n---\n\n如果您需要更详细的报告（如全量系统快照或存储网络概览），请随时告诉我。",
			"token": 0,
			"timestamp": "2025-12-30T21:09:55.1063165+08:00"
		}
	]
}
```

#### 400-参数错误
可能的原因：
- 没有填写`chat_id`字段或该字段被设为空字符串
- `message_id`或`size`类型错误

#### 500-数据库查询错误
### 消息发送与接收路由 `/api/v2/chat/`, GET/POST

```
[GIN-debug] GET    /api/v2/chat/             --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).OneTimeChatForGin.func1 (4 handlers)
[GIN-debug] POST   /api/v2/chat/             --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).OneTimeChatForGin.func3 (5 handlers)
```

- 注意尾部有斜杠`/`
- 这个路径同时还有一个DELETE请求方法的版本, 那个是用来删除对话的

#### 请求DTO

```go
type ChatMessage struct {
		ChatID  string `form:"chat_id" json:"chat_id" binding:"omitempty" gorm:"column:chat_id;type:varchar(36)"`
		Content string `form:"message" json:"message" binding:"required" gorm:"column:content;type:text"`
}
```

```ts
interface ChatMessage {
		chat_id?: string;
		message: string;
}
```

- 如果是新对话, 请不要设置`chat_id`，留空即可, 后端自动生成新的对话ID
- 如果是已有的对话, 那么在该对话的所有请求中都必须携带对话ID

#### 额外请求头设置
```
X-SSE-Retry: true
```

- 如果前端没有拿到历史消息, 请不要设置该请求头
- 如果已经拿到历史消息，请设置该请求头的值为`true`
#### 路由推送流程示意图
[原始ExclidDraw工程文件 点我定位](docs/架构草图/LLM聊天SSE路由事件流程.md)
![](LLM聊天SSE路由事件流程.png)
#### 请求示例

##### 新对话
```json
{
	"chat_id": "",
	"message": "请用一句话介绍你自己"
}
```
不设置额外请求头

##### 不是新对话但是没有获取历史消息
```json
{
	"chat_id": "3d13de44-09eb-432b-aff9-eb4c7aa80f82",
	"message": "我们又见面了"
}
```

不设置额外请求头

##### 不是新对话且已经获取历史消息
```json
{
	"chat_id": "3d13de44-09eb-432b-aff9-eb4c7aa80f82",
	"message": "我们又见面了"
}
```

设置请求头:
```
X-SSE-Retry: true
```

#### 响应DTO
##### 历史消息响应DTO

```go
type SimpleMessage struct {
	MessageID uint `json:"message_id" gorm:"column:id;"`

	ChatID string `json:"chat_id" gorm:"column:chat_id;type:varchar(36)"`
	// Role 对话角色, 实际上对应数据库中的Type字段, 也就是llms.ChatMessageType
	Role    string `json:"role" gorm:"column:type;type:varchar(12)"`
	Content string `json:"content" gorm:"column:content;type:text"`

	// Token 消息预计花费的Token数目(调试用)
	Token int `json:"token" gorm:"column:token;comment:消息预计消耗的Token数(从Channel通道出来之后由worker进行计算)"`
	// Timestamp 消息时间戳, 实际上对应数据库中的created_at字段
	Timestamp time.Time `json:"timestamp" gorm:"column:created_at"`
}
```

```ts
interface SimpleMessage {
  /** 消息ID */
  message_id: number;
  
  /** 聊天ID */
  chat_id: string;
  
  /** 对话角色，对应数据库中的Type字段，即llms.ChatMessageType */
	// 目前来说只有human和ai这两种
  role: string;
  
  /** 消息内容 */
  content: string;
  
  /** 消息预计花费的Token数目(调试用) */
  token: number;
  
  /** 消息时间戳，对应数据库中的created_at字段 */
  timestamp: Date;
}

```

##### 流式推送响应示例
###### 无JSON格式
```
event:thinking
data:AI正在生成回复
```

使用该格式的事件有: 
- `init`事件: 直接给出新对话的ID
```
event:init
data:b150b54e-9540-49ba-b912-9c16bb7eec85
```
- `thinking`事件: (不包含AI思考过程, 只是后端根据路由流程手打的, 仅作参考用途)
```
event:thinking
data:AI正在判断是否调用工具
```
- `log`事件: 日志消息, 比如保存对话消息这种
```
event:log
data:AI回复已保存
```
- `done`事件: 表示路由即将退出
```
event:done
data:对话推送结束
```

###### 有JSON格式
```json
event:message
data:{"message":"无法"}
```

- 仅有`message`事件和`history`事件是这种格式
- 可直接JSON解析
- 一次吐一个词

- 历史消息里的`message_id`是用来进行滚动拉取的
- 默认抓取50条，没有相关DTO用来设置对话路由中返回的历史消息数量；需要更多消息请自行实现滚动拉取
```json
event:history
data:{"history":[{"message_id":232,"chat_id":"b150b54e-9540-49ba-b912-9c16bb7eec85","role":"human","content":"你好","token":2,"timestamp":"2026-01-01T16:50:09.622341+08:00"},{"message_id":233,"chat_id":"b150b54e-9540-49ba-b912-9c16bb7eec85","role":"ai","content":"\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n- **ID: 14** - `192.168.100.133` (Linux)\n- **ID: 15** - `192.168.100.135` (Windows)\n\n你可以让我执行以下任务：\n- 检查设备心跳/连接活性\n- 获取核心健康状态（CPU、内存、运行时间）\n- 查看存储与网络概览\n- 执行基础资产发现\n- 获取全量系统快照\n- 远程重启设备\n\n请告诉我你需要做什么，例如：“检查一下 192.168.100.133 的健康状态”。","token":204,"timestamp":"2026-01-01T16:50:09.7022833+08:00"},{"message_id":234,"chat_id":"b150b54e-9540-49ba-b912-9c16bb7eec85","role":"human","content":"你是基于什么目的被开发出来的呢？","token":19,"timestamp":"2026-01-01T16:53:39.0383448+08:00"},{"message_id":235,"chat_id":"b150b54e-9540-49ba-b912-9c16bb7eec85","role":"ai","content":"\n我被开发出来的核心目的是**作为网络运维人员的智能辅助工具**，通过自动化和简化网络设备的监控与维护流程，来提升工作效率和准确性。\n\n具体来说，我的设计目标包括：\n\n1.  **意图理解与自动化**：将你用自然语言提出的模糊需求（比如“检查一下服务器状态”），自动转化为精确的、可执行的技术操作（比如调用“核心健康自检”和“心跳/连接活性检测”工具）。\n\n2.  **降低操作门槛**：你不需要记住复杂的命令行指令或 SNMP OID（对象标识符），只需要用日常语言告诉我你的目标，我就能帮你完成。\n\n3.  **集中化管理**：在一个统一的对话界面中，帮你管理多个不同操作系统（如 Linux、Windows）的网络设备，无需在多个系统或工具之间来回切换。\n\n4.  **提高响应速度**：对于常规的检查和诊断任务，我可以快速执行并返回结果，帮助你更快地定位和解决问题。\n\n总而言之，我的存在是为了让你从繁琐、重复的基础运维工作中解放出来，更专注于解决复杂问题和优化网络架构。你可以随时向我下达指令，我会尽力为你完成。","token":431,"timestamp":"2026-01-01T16:53:39.1144004+08:00"}]}
```
### 【侧边栏】获取历史对话列表 `/api/v2/chat/list`, GET/POST

```
[GIN-debug] GET    /api/v2/chat/list         --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).GetChatListForGin.func7 (4 handlers)
[GIN-debug] POST   /api/v2/chat/list         --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).GetChatListForGin.func8 (4 handlers)
```

#### 请求DTO
```go
type ChatListReq struct {
				// Page 页码, 默认为1 (下标从1开始)
				Page int `form:"page" json:"page" binding:"omitempty"`
				// Size 每页数量, 默认为20
				Size int `form:"size" json:"size" binding:"omitempty"`

				// MaxTitleLength 最大标题长度, 默认且最高为50
				MaxTitleLength int `form:"max_title_length" json:"max_title_length" binding:"omitempty"`
}
```

```ts
interface ChatListReq {
				page?: number;
				size?: number;
				max_title_length?: number;
}
```

- `标题`其实指的是对话历史中AI的第一条回复
- 所有参数均可不填
- 不能填浮点数

#### 请求示例
- 获取第三页列表, 爬取4条对话, 标题长度限制为10个字符(包括换行符)
- 支持GET `查询字符串传参`
```params
size: 3
page: 4
max_title_length: 10
```

- 默认行为
```json
{}
```

```json
{
	"page": -1,
	"size": -1,
	"max_title_length": -1
}
```
*自动修正为正数*

#### 响应DTO
```go
type SimpleChat struct {
	ChatID string `json:"chat_id" gorm:"column:chat_id;type:varchar(36)"`
	// Title 对话标题(实际上就是对话历史里的第一条内容)
	Title     string `json:"title" gorm:"column:content;type:text"`
	CreatedAt string `json:"created_at" gorm:"column:min_time"`
}
```
- `gorm` 标签不用看, 看的是`json`标签

```ts
interface SimpleChat {
  chat_id: string;
  title: string;
  created_at: string;
}
```


#### 响应示例
##### 200-查询成功
```json
{
	"status_code": 200,
	"message": "查询成功",
	"data": [
		{
			"chat_id": "b150b54e-9540-49ba-b912-9c16bb7eec85",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2026-01-01 16:50:09.7022833+08:00"
		},
		{
			"chat_id": "48114fe5-bc21-4fcf-90d9-7f63e05b23ac",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2026-01-01 16:48:29.1419092+08:00"
		},
		{
			"chat_id": "7a5eabdc-403a-47ed-8c9f-3c099328d23e",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-31 22:51:30.4096748+08:00"
		},
		{
			"chat_id": "3d13de44-09eb-432b-aff9-eb4c7aa80f82",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-31 22:32:16.2901052+08:00"
		},
		{
			"chat_id": "1b67bac5-a35c-4445-903b-c49fc0d97542",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-31 22:19:41.2950416+08:00"
		},
		{
			"chat_id": "ede0ad1e-7ddd-472d-9f29-c8cb12228dee",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前，我可以看到以下资产：\n",
			"created_at": "2025-12-30 22:29:15.2850472+08:00"
		},
		{
			"chat_id": "5c3b5692-37f0-42ca-a7c0-6676fbe5b60c",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-30 22:23:01.626214+08:00"
		},
		{
			"chat_id": "5fe79b2f-8e6b-49a5-a1ff-c63e76191a97",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-30 21:09:10.3037409+08:00"
		},
		{
			"chat_id": "a899a4c2-0a45-4537-8dc6-b754c1e589a6",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和监控网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-30 21:01:26.1013058+08:00"
		},
		{
			"chat_id": "7132a9c4-75a1-4121-8bae-8180afd807ed",
			"title": "\n你好！我是你的网络运维辅助 AI。\n\n我可以帮助你管理和维护网络设备。目前我可以看到以下资产：\n\n",
			"created_at": "2025-12-30 20:46:54.4272134+08:00"
		}
	]
}
```
##### 400-参数错误
- 可能是填错类型了
##### 500-数据库查询错误
### 删除对话路由 `/api/v2/chat/delete` DELETE
```
[GIN-debug] DELETE /api/v2/chat/delete       --> backend/routers/api/v2.LLMChatRouterInit.(*LLMChatController).DeleteChatForGin.func4 (4 handlers)
```

#### 请求DTO
- 没有DTO, 是直接解析到字典里的
- 参数的字段名仅能为`chat_id`, 类型仅能为`string`，大小写敏感; 且必须只能有这一个键

#### 请求示例与响应示例
##### 参数为空
```json
{}
```

```json
{
	"status_code": 400,
	"message": "参数错误",
	"data": null
}
```
- 因为没有参数所以报错
##### 参数有效且对话存在
```json
{
	"chat_id": "4f6e919f-e4b3-4b97-a51c-0b1045785f18"
}
```

```json
{
	"status_code": 200,
	"message": "对话已永久删除",
	"data": null
}
```
- 数据模型没有软删除标记, 所以会永久删除
##### 参数有效但对话不存在
```json
{
	"chat_id": "4f6e919f-e4b3-4b97-a51c-0b1045785f18"
}
```

```json
{
	"status_code": 200,
	"message": "对话已永久删除",
	"data": null
}
```
- 删除0条也是删除

##### 参数字段名设置错误
```json
{
	"chat_i": "4f6e919f-e4b3-4b97-a51c-0b1045785f18"
}
```

```json
{
	"status_code": 400,
	"message": "参数错误",
	"data": null
}
```

##### 参数字段过多
```json
{
	"chat_id": "4f6e919f-e4b3-4b97-a51c-0b1045785f18",
	"message": "你好"
}
```

```json
{
	"status_code": 400,
	"message": "参数错误",
	"data": null
}
```

##### 参数类型错误
```json
{
	"chat_id": 123
}
```

```json
{
	"status_code": 400,
	"message": "参数错误",
	"data": null
}
```

## 告警路由组 `/api/v2/alert`
### 告警消息推送路由 `/api/v2/alert/feed`, GET/POST
```
[GIN-debug] GET    /api/v2/alert/feed        --> backend/routers/api/v2.AlarmRouterInit.(*AlertPusherController).PusherForGin.func1 (4 handlers)
[GIN-debug] POST   /api/v2/alert/feed        --> backend/routers/api/v2.AlarmRouterInit.(*AlertPusherController).PusherForGin.func2 (4 handlers)
```

- 本路由不会推送历史日志, 是推送实时日志的，所以没有SSE重连逻辑

#### 请求DTO
```go
type alertPuber struct {
	// Interval 消息推送间隔, 默认值是1000(ms)
	Interval int `form:"-" json:"-" default:"1000"`
	// BufferSize 推送缓冲区大小, 默认值是16
	BufferSize int `form:"-" json:"-" yaml:"-" xml:"-" default:"16"`
	// Timeout 客户端注册超时时间, 默认值是3000(ms), 也即3秒
	Timeout int `form:"timeout" json:"timeout" default:"3000" binding:"omitempty"`
}
```

```ts
interface alertPuber {
	timeout?: number 
}
```

- `interval`: 该参数用于控制日志推送间隔, 但实际上无法使用; 使用了`"-"`标记键, 表示后端进行序列化会忽略该字段; 默认值为1000
- `buffer_size`: 该参数用于控制日志推送缓冲区大小; 使用了`"-"`标记键, 表示后端进行序列化会忽略该字段; 默认值为16, 即缓存16条告警日志
- `timeout`: 该参数用于控制等待sub-pub客户端注册超时时间, 可选, 默认为3000(单位为毫秒)

#### 请求示例
##### GET表单
- 空字段, 使用默认行为
- 设置注册超时时间为`10`毫秒:
```
timeout: 10
```

##### POST消息体
- 空的大括号, 使用默认行为
```json
{}
```
- 设置注册超时时间为`1000`毫秒
```json
{
	"timeout": 1000
}
```

#### 响应DTO
```go
type AlarmMessage struct {
	// AgentId SNMP客户端数据库中的ID
	AgentId uint `json:"agent_id"`
	// Timestamp 分析数据时的时间(秒时间戳)
	Timestamp int64 `json:"timestamp"`

	// Type 告警类型(为healthy、warning、critical、lost_connect)
	Type map[string]AlertType `json:"type"`
	// Digest 告警摘要
	Digest string `json:"-"`
	// Payload 消息载荷(存储触发告警的内容)
	Payload map[string]any `json:"-"`
}
```

```ts
interface AlarmMessage {
  // AgentId SNMP客户端数据库中的ID
  agent_id: number;
  // Timestamp 分析数据时的时间(时间戳)
  timestamp: number;

  // Type 告警类型(为healthy、warning、critical、lost_connect)
  type: Record<string, AlertType>;
  // Digest 告警摘要 - 由于json tag为'-'，在TS中通常不包含
  // Payload 消息载荷(存储触发告警的内容) - 由于json tag为'-'，在TS中通常不包含
}
```

#### 有效响应示例
```
{"message":{"agent_id":14,"timestamp":1767621256,"type":{"cpu_stat":"lost_connect","memory_stat":"healthy","netif_stats":"healthy"}}}
```

##### SSE开始前的HTTP响应
###### 400-参数错误
###### 500-SSE服务推送初始化异常

#### SSE事件流程
*以有序列表的序号，由小到大，对应SSE开始和SSE退出*
1. `init`事件, 字符串类型:
	```
	event:init
	data:已注册告警推送客户端
	```
	告诉客户端, 后端已完成sub-pub订阅注册, 接下来将开始每秒推送日志
2. `message`事件, JSON序列化:
	```
	event:message
	data:{"message":{"agent_id":14,"timestamp":1767621256,"type":{"cpu_stat":"lost_connect","memory_stat":"healthy","netif_stats":"healthy"}}}
	```
	每秒推送日志
3. `date`事件, 字符串:
	```
		event:date
	data:2026-01-05 21:54:17
	```
	每秒报时, 当心跳包用 
4. `error`事件, 字符串:
	流推送异常的时候可能会弹出, 届时会自动中断SSE连接
5. `done`事件, 字符串:
	- 除非客户端自己断开, 或是被代理服务中断连接, 否则不会触发该事件
	- 没有客户端超时处理

	
***
# 页面底部