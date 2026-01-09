package v2

import (
	"log"
	"sync"
	"time"
)

type TaskMsg = *LabeledActionResult

// TaskResultPusherChan 推送任务结果管道, 由JobHub启动
var TaskResultPusherChan chan TaskMsg

type LastestTaskHub struct {
	mu     sync.RWMutex
	Notify chan semaphore

	lastestResult TaskMsg
}

func NewLastestTaskHub() *LastestTaskHub {
	return &LastestTaskHub{
		Notify: make(chan semaphore),
	}
}
func (h *LastestTaskHub) GetLatestData() TaskMsg {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.lastestResult
}
func (h *LastestTaskHub) UpdateAndNotify(data TaskMsg) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.lastestResult = data
	select {
	case h.Notify <- semaphore{}:
		// 如果通道没有阻塞, 说明接收方已经拿到了最新的数据
	default:
		// 如果通道被阻塞, 说明接收方没有处理数据, 直接更新已有数据
	}
}
func (h *LastestTaskHub) Destroy() {
	close(h.Notify)
}
func (h *LastestTaskHub) Reset() {
	h.lastestResult = nil
	h.Notify = make(chan semaphore, 1)
}

type TaskClient struct {
	// UUID 不同会话所可能关注的任务唯一标识符
	UUID string

	chanSize int
	Chan     chan TaskMsg
}

func NewTaskClient(uuid string, chanSize int) *TaskClient {
	if chanSize <= 0 {
		chanSize = 16
	}

	return &TaskClient{
		UUID:     uuid,
		chanSize: chanSize,
		Chan:     make(chan TaskMsg, chanSize),
	}
}

type TaskClients struct {
	mu      sync.RWMutex
	clients map[*TaskClient]bool
}

var taskClients = TaskClients{
	clients: make(map[*TaskClient]bool),
}

func (c *TaskClients) Register(ch *TaskClient) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.clients[ch] = true
}
func (c *TaskClients) Unregister(ch *TaskClient) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.clients, ch)
}

// TaskResultPusherHub 推送任务结果
type TaskResultPusherHub struct {
	stateHub *LastestTaskHub
	C        *TaskClients

	waitWhenNoResult float64

	Register   chan *TaskClient
	Unregister chan *TaskClient

	ResultChan chan TaskMsg

	quit chan semaphore
}

func NewTaskResultPusherHub() *TaskResultPusherHub {
	cacheSize := 16
	waitWhenNoResult := 0.5
	resultChanSize := 16

	return &TaskResultPusherHub{
		stateHub:         NewLastestTaskHub(),
		C:                &taskClients,
		Register:         make(chan *TaskClient, cacheSize),
		Unregister:       make(chan *TaskClient, cacheSize),
		quit:             make(chan semaphore),
		ResultChan:       make(chan TaskMsg, resultChanSize),
		waitWhenNoResult: waitWhenNoResult,
	}
}
func (taskPusher *TaskResultPusherHub) ListenLatestResult() {
	log.Printf("任务结果推送中继层正在运行")
	waitDuration := time.Duration(taskPusher.waitWhenNoResult) * time.Second
	go func() {
		for {
			select {
			case result := <-taskPusher.ResultChan:
				log.Printf("推送数据中继层接收到数据: %+v", result)
				taskPusher.stateHub.UpdateAndNotify(result)
			default:
				time.Sleep(waitDuration)
			}
		}
	}()
}
func (taskPusher *TaskResultPusherHub) RunPusher() {
	go func() {
		for {
			select {
			case c := <-taskPusher.Register:
				taskPusher.C.Register(c)
			case c := <-taskPusher.Unregister:
				taskPusher.C.Unregister(c)
				close(c.Chan) // 删除并关闭针对该客户端的通道
			case <-taskPusher.stateHub.Notify:
				result := taskPusher.stateHub.GetLatestData()
				for c := range taskPusher.C.clients {
					select {
					case c.Chan <- result:
					default:
						// 删除并关闭针对该客户端的通道
						taskPusher.Unregister <- c
					}
				}
			case <-taskPusher.quit:
				for c := range taskPusher.C.clients {
					taskPusher.C.Unregister(c)
					close(c.Chan) // 删除并关闭针对该客户端的通道
				}
			}
		}
	}()
}
func (taskPusher *TaskResultPusherHub) Stop() {
	if taskPusher == nil {
		log.Printf("任务结果推送服务本身未开启")
		return
	}

	if taskPusher.quit == nil {
		log.Printf("用于关闭任务结果推送服务的Channel未开启")
		return
	}

	taskPusher.quit <- semaphore{}
}
