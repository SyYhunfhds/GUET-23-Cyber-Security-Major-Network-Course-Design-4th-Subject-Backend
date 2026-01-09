package action_dispatcher

import (
	"backend/DTO"
	monitor_v2 "backend/entity/monitor/v2"
	hubV2 "backend/hubs/v2"
	"backend/pkg/tokenizer"
	"context"
	"encoding/json"
	"errors"
	"log"
	"testing"
)

var kaliAgentCfg = &DTO.AgentConfigDTO{
	Target:      "192.168.100.133",
	Port:        161,
	RWCommunity: "SyYhunfhds",
	ROCommunity: "bQgAaIbBdCcY",
	Version:     2,
}
var kaliAgent, _ = monitor_v2.NewLinuxMonitorV2(kaliAgentCfg)

func initAllAgents() {
	_ = kaliAgent.Connect()
}

var actionDispatcher = hubV2.DefaultAsyncDispatcher()

func init() {
	actionDispatcher.Init()
}

func getTokenFromObj(res any) int {
	jsonByte, _ := json.Marshal(res)
	jsonStr := string(jsonByte)
	log.Printf("JSON序列化内容: \n%v", jsonStr)

	return tokenizer.GetTokenCount(jsonStr)
}

func TestSimpleInventoryDetect(t *testing.T) {
	fn := actionDispatcher.GetFixedAction(hubV2.KSimpleInventoryDetect)
	res, err := fn(context.Background(), kaliAgent, []any{})

	if err != nil {
		t.Error(err)
	}
	log.Printf("基础系统资产探测: %v", res)
	log.Printf("LLM Token 预计消耗: %v", getTokenFromObj(res))
}
func TestCoreHealthCheck(t *testing.T) {
	fn := actionDispatcher.GetFixedAction(hubV2.KCoreHealthCheck)
	res, err := fn(context.Background(), kaliAgent, []any{})
	if err != nil {
		t.Error(err)
	}
	log.Printf("核心健康检查: %v", res)
	log.Printf("LLM Token 预计消耗: %v", getTokenFromObj(res))
}
func TestFullSystemSnapshot(t *testing.T) {
	fn := actionDispatcher.GetFixedAction(hubV2.KFullSystemSnapshot)
	res, err := fn(context.Background(), kaliAgent, []any{})
	if err != nil {
		t.Error(err)
	}
	log.Printf("全系统快照: %v", res)
	log.Printf("LLM Token 预计消耗: %v", getTokenFromObj(res))
}
func TestStorageAndNetworkOverview(t *testing.T) {
	fn := actionDispatcher.GetFixedAction(hubV2.KStorageAndNetworkOverview)
	res, err := fn(context.Background(), kaliAgent, []any{})
	if err != nil {
		t.Error(err)
	}
	log.Printf("存储与网络概览: %v", res)
	log.Printf("LLM Token 预计消耗: %v", getTokenFromObj(res))
}
func TestHeartbeat(t *testing.T) {
	fn := actionDispatcher.GetFixedAction(hubV2.KHeartbeat)
	res, err := fn(context.Background(), kaliAgent, []any{})
	if err != nil {
		t.Error(err)
	}
	log.Printf("心跳检测结果: %v", res)
	log.Printf("LLM Token 预计消耗: %v", getTokenFromObj(res))
}
func TestRemoteRebootNotSupported(t *testing.T) {
	fn := actionDispatcher.GetFixedAction(hubV2.KRemoteReboot)
	_, err := fn(context.Background(), kaliAgent, []any{})
	if err != nil {
		if errors.Is(err, hubV2.ErrInterfDependencyLack) {
			log.Printf("不支持远程重启")
		} else {
			t.Error(err)
		}
	}
}
