package main

import (
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	r = NewRouter()
	AppCtx.SimpleLog.Infof("告警配置内容为: %#v", AppCtx.Config.Alarm)

	go StartMetricCollectorV2()
	// defer关键字会在执行时固定函数的参数
	// 而实例实际上也是传给其方法的一个参数, defer的时候实例还没有初始化好, 直接关闭的话就会遇到空指针异常
	// defer MetricCollector.Stop() // 第五个炸
	// defer MetricPersistor.Stop() // 第四个炸

	go StartMetricClientPusherV2()
	// defer MetricPusherHub.Stop() // 第三个炸

	go StartTaskPoolV2()
	// defer TaskPoolHub.Shutdown()  // 第二个炸
	// defer TaskResultPusher.Stop() // 第一个炸

	AppCtx.SimpleLog.Infof("非必要服务已进行协程初始化")

	AppCtx.SimpleLog.Infof("正在初始化hubs上下文集成器")
	go PatchHubs()

	go APIRegister(r)
	AppCtx.SimpleLog.Infof("正在初始化路由组")

	for {
		select {
		case <-APIDone:
			AppCtx.SimpleLog.Infof("API服务已完成初始化")
			goto startGin
		default:
			time.Sleep(3 * time.Second)
			AppCtx.SimpleLog.Infof("等待API服务启动完毕")
		}
	}

startGin:
	srv := &http.Server{
		Addr:         AppCtx.Config.Server.Addr,
		Handler:      r,
		ReadTimeout:  0, // 为了防止SSE连接断开
		WriteTimeout: 0,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	runHTTPOnce := sync.Once{}

	for {
		select {
		case <-quit:
			AppCtx.SimpleLog.Infof("正在关闭HTTP服务")
			if err := srv.Shutdown(nil); err != nil {
				AppCtx.SimpleLog.Errorf("HTTP服务关闭失败: %v", err)
			}
			AppCtx.SimpleLog.Infof("HTTP服务已关闭")

			goto End
		default:
			runHTTPOnce.Do(func() {
				AppCtx.SimpleLog.Infof("已启动HTTP服务, 正在监听: %v", AppCtx.Config.Server.Addr)
				go func() {
					if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
						AppCtx.SimpleLog.Errorf("HTTP服务启动失败: %v", err)
					}
					// AppCtx.SimpleLog.Infof("HTTP服务已启动, 正在监听: %v", AppCtx.Config.Server.Addr)
				}()
			})
		}
	}
End:
	// AppCtx.Config.Save() // 回写配置

	TaskResultPusher.Stop()
	TaskPoolHub.Shutdown()
	MetricPusherHub.Stop()
	MetricPersistor.Stop()

	MetricAnalyzer.Stop()
	MetricAlertPusher.Stop()

	MetricCollector.Stop()
	HubContext.ChatPersistor.Stop()
	AppCtx.SimpleLog.Infof("所有异步服务已关闭")
}
