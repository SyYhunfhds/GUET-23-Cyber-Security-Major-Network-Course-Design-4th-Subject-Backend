package hub

import (
	hubV2 "backend/hubs/v2"
	"testing"
)

func TestUniqueClient(t *testing.T) {
	pusher1 := hubV2.NewMetricPusherHub()
	pusher2 := hubV2.NewMetricPusherHub()

	client1 := pusher1.C
	client2 := pusher2.C

	if &client1 != &client2 {
		t.Error("两个实例的缓存实例应该相同")
	}
}
