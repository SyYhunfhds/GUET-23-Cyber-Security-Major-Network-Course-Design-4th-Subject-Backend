package v1

import (
	"backend/entity/models"
	"backend/entity/monitor/v1"
	"log"
	"sync"
	"time"

	"gorm.io/gorm"
)

type DataMetricMsg = models.SystemMetrics

var notifyChan = make(chan struct{})

// rawStataHub 状态管理器原型
type rawStateHub struct {
	// latestData any

	// mu 读写互斥锁
	mu sync.RWMutex
	// Notify 基于空结构体的通道，用于管道辅助通信
	//
	// 不同实例均共享位于backend/services/snmp-collector-async-service.go中的notifyChan通道
	Notify chan struct{}
}

type MetricStateHub struct {
	rawStateHub

	db *gorm.DB
	// pessimisticLatency
	//
	// 有时采集延迟比较大(不包括等待流量带来的延迟), 需要适当增大一下管理器本身的延迟
	pessimisticLatency time.Duration
	latestData         *DataMetricMsg
}

var MetricStateHubInst *MetricStateHub

// InitMetricStateHub 初始化状态管理器
//
// 由于管理器绑定了数据库逻辑，所以需要一个数据库连接实例
func InitMetricStateHub(db *gorm.DB) {
	MetricStateHubInst = &MetricStateHub{
		rawStateHub: rawStateHub{
			Notify: notifyChan,
		},
		pessimisticLatency: time.Millisecond * 500,
		db:                 db,
	}
}

func (msh *MetricStateHub) New(db *gorm.DB) *MetricStateHub {
	return &MetricStateHub{
		rawStateHub: rawStateHub{
			Notify: make(chan struct{}, 1),
		},
		pessimisticLatency: time.Millisecond * 500,
		db:                 db,
	}
}
func (msh *MetricStateHub) Destroy() {
	close(msh.Notify)
}
func (msh *MetricStateHub) Reset() {
	msh.latestData = nil
	msh.Notify = make(chan struct{}, 1)
}

func (msh *MetricStateHub) UpdateAndNotify(data *DataMetricMsg) {
	msh.mu.Lock()
	msh.latestData = data
	msh.mu.Unlock()
	// 这里还需要补上数据库逻辑

	select {
	case msh.Notify <- struct{}{}:
		// 如果通道没有被阻塞，说明接收方已经读取最新数据，可以发送通知
	default:
		// 如果通道被阻塞，说明接收方没有读取最新数据，不能发送通知
	}
}
func (msh *MetricStateHub) RunCollector(duration time.Duration, m v1.Monitor, wg *sync.WaitGroup) {
	if duration.Seconds() <= 0 {
		duration = time.Second * 1 // 默认采集间隔为1秒
	}
	outerDuration := duration + msh.pessimisticLatency // 轮询采集的间隔, 不是采集服务本身的间隔
	ticker := time.NewTicker(outerDuration)
	defer ticker.Stop()
	defer wg.Done()

	lastData := &models.SystemMetrics{}
	for range ticker.C {
		data, err := m.GetMetricsV2(duration)
		if err != nil {
			data = lastData             // 使用上一次的数据
			data.Timestamp = time.Now() // 刷新时间戳
		}
		msh.UpdateAndNotify(data)
		_ = msh.createRecord(m, data)

		lastData = data
		log.Printf("已更新SNMP Agent %s 的数据, 时间戳为: %s", m.GetTarget(), data.Timestamp)
	}
}
func (msh *MetricStateHub) GetLatestData() *DataMetricMsg {
	msh.mu.RLock()
	defer msh.mu.RUnlock()
	return msh.latestData
}

// MetricStateHub的私有方法
func (msh *MetricStateHub) createRecord(m v1.Monitor, data *DataMetricMsg) error {
	err := msh.db.Model(&models.MetricLog{}).
		Create(&models.MetricLog{
			Target:    m.GetTarget(),
			Port:      m.GetPort(),
			OSType:    m.GetOSType(),
			Metadata:  *data,
			CreatedAt: time.Now(),
		}).Error

	return err
}

type SnmpLogService struct {
	db *gorm.DB
}

func NewSnmpLogService(db *gorm.DB) *SnmpLogService {
	return &SnmpLogService{
		db: db,
	}
}

// MetricStateClientHub 采集服务推送客户端状态管理器
type MetricStateClientHub struct {
	stateHub   *MetricStateHub
	historySvc *SnmpLogService

	// clients 客户端注册表，用于扇出推送
	clients map[chan DataMetricMsg]bool

	// Register 注册通道
	Register chan chan DataMetricMsg
	// Unregister 注销通道
	Unregister chan chan DataMetricMsg

	quit chan struct{}
}

const mschMagicNumber = 128

func NewMetricStateClientHub(stateHub *MetricStateHub) *MetricStateClientHub {
	return &MetricStateClientHub{
		stateHub:   stateHub,
		historySvc: NewSnmpLogService(stateHub.db), // 直接借一下StateHub的DB实例
		clients:    make(map[chan DataMetricMsg]bool),
		Register:   make(chan chan DataMetricMsg, mschMagicNumber),
		Unregister: make(chan chan DataMetricMsg, mschMagicNumber),
		quit:       make(chan struct{}, 1),
	}
}
func (msch *MetricStateClientHub) RunPusher() {
	go func() {
		// 后台监听所有SSE路由请求，并推送采集日志
		for {
			select {
			// 注册客户端
			case client := <-msch.Register:
				msch.clients[client] = true
			case client := <-msch.Unregister:
				if _, ok := msch.clients[client]; ok {
					delete(msch.clients, client)
					close(client) // 关闭针对该客户端的通道
				}

			case <-msch.stateHub.Notify:
				{
					data := msch.stateHub.GetLatestData()

					// 遍历客户端通道进行广播
					for clientChan := range msch.clients {
						select {
						case clientChan <- *data:
						default:
							// 如果通道被阻塞，说明客户端已经断开连接，需要注销该客户端
							msch.Unregister <- clientChan
						}
					}
				}

			case <-msch.quit:
				for client := range msch.clients {
					delete(msch.clients, client)
					close(client) // 关闭针对该客户端的通道
				}

				return
			}
		}
	}()
}
