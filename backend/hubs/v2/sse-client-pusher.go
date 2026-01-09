package v2

import (
	monitorV2 "backend/entity/monitor/v2"
	"log"
	"sync"
	"time"
)

// semaphore 信号量(一个空结构体)
type semaphore struct{}
type stateHubCore struct {
	mu     sync.RWMutex
	Notify chan semaphore
}

type MetricState struct {
	stateHubCore

	latestData MetricMsg
}

func NewMetricState() *MetricState {
	return &MetricState{
		stateHubCore: stateHubCore{
			Notify: make(chan semaphore),
		},
	}
}
func (ms *MetricState) Destroy() {
	close(ms.Notify)
}
func (ms *MetricState) UpdateAndNotify(data MetricMsg) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.latestData = data
	select {
	case ms.Notify <- semaphore{}:
		// 如果通道没有阻塞, 说明接收方已经拿到了最新的数据
	default:
		// 如果通道被阻塞, 说明接收方没有处理数据, 直接更新已有数据
	}
}
func (ms *MetricState) GetLatestData() MetricMsg {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	return ms.latestData
}
func (ms *MetricState) Reset() {
	ms.latestData = nil
	ms.Notify = make(chan semaphore, 1)
}

// MetricMsg 推送的实时采集信息数据结构体指针
type MetricMsg *monitorV2.CalcedSystemMetrics

// MetricPusherChan 实时采集信息推送管道
//
// 由SNMPPersistor启动
var MetricPusherChan chan MetricMsg

type Client struct {
	// AgentId 客户端所指定的要关注的采集信息的AgentId
	AgentId uint

	chanSize int
	Chan     chan MetricMsg
}

func NewClient(agentId uint, chanSize int) *Client {
	if chanSize <= 0 {
		chanSize = 16
	}

	c := &Client{
		AgentId:  agentId,
		chanSize: 16,
	}
	c.Chan = make(chan MetricMsg, c.chanSize)
	return c
}

type clients struct {
	mu      sync.RWMutex
	clients map[*Client]bool
}

var c = clients{
	clients: make(map[*Client]bool),
}

func (c *clients) Register(ch *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.clients[ch] = true
}
func (c *clients) Unregister(ch *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.clients, ch)
}

// MetricPusherHub 向客户端推送最新的采集信息
type MetricPusherHub struct {
	stateHub *MetricState
	// C 推送客户端注册表, 用于扇出推送
	C *clients

	Register   chan *Client
	Unregister chan *Client

	quit chan semaphore
}

func NewMetricPusherHub() *MetricPusherHub {
	cacheSize := 16

	return &MetricPusherHub{
		stateHub: NewMetricState(),

		C:          &c, // 全局共享同一个缓存实例
		Register:   make(chan *Client, cacheSize),
		Unregister: make(chan *Client, cacheSize),
		quit:       make(chan semaphore),
	}
}

// ListenLatestData 监听最新数据
func (msgPusher *MetricPusherHub) ListenLatestData() {
	log.Printf("采集数据推送中继层正在运行")
	go func() {
		for {
			select {
			case data := <-MetricPusherChan:
				// log.Printf("推送数据中继层接收到数据: %+v", data)
				msgPusher.stateHub.UpdateAndNotify(data)
			default:
				time.Sleep(time.Millisecond * 200)
			}
		}
	}()
}

// RunPusher 启动客户端推送服务
func (msgPusher *MetricPusherHub) RunPusher() {
	go func() {
		for {
			select {
			case c := <-msgPusher.Register:
				msgPusher.C.Register(c)
			case c := <-msgPusher.Unregister:
				msgPusher.C.Unregister(c)
				close(c.Chan) // 关闭针对该客户端的通道
			case <-msgPusher.stateHub.Notify:
				data := msgPusher.stateHub.GetLatestData()
				for c := range msgPusher.C.clients {
					select {
					case c.Chan <- data:
					default:
						// 删除并关闭针对该客户端的通道
						msgPusher.Unregister <- c
					}
				}
			case <-msgPusher.quit:
				for c := range msgPusher.C.clients {
					msgPusher.C.Unregister(c)
					close(c.Chan) // 关闭针对该客户端的通道
				}
			}
		}
	}()
}
func (msgPusher *MetricPusherHub) Stop() {
	if msgPusher == nil {
		log.Printf("推送数据中继层未初始化")
		return
	}

	msgPusher.quit <- semaphore{}
}
