package job_hub

import (
	hubV2 "backend/hubs/v2"
	"errors"
	"testing"
)

// 测试单个任务是否能正常添加到任务队列
func TestJobAppend(t *testing.T) {
	jobHub := hubV2.DefaultJobHub()
	jobHub.Init()
	defer jobHub.Shutdown()

	newJob := hubV2.DefaultJob(nil)
	if err := jobHub.Push(newJob); err != nil {
		t.Errorf("任务添加失败: %v", err)
	}
}

// 测试通道满时是否会报错
func TestBufferFull(t *testing.T) {
	priSize := 32
	secSize := 128
	workerSize := 1

	jobHub := hubV2.NewJobHub(priSize, secSize, workerSize, nil, nil)
	jobHub.Init()
	defer jobHub.Shutdown()

	for i := 0; i < (priSize+secSize)*2; i++ {
		newJob := hubV2.DefaultJob(nil)
		if err := jobHub.Push(newJob); err != nil {
			if !errors.Is(err, hubV2.ErrJobBufferFull) && i > priSize+secSize {
				t.Errorf("异常%v不为通道满无法存入, 此时已是第%v个任务", err, i)
				return
			}
			// log.Printf("第%v次添加任务时失败: %v", i+1, err)
		}
	}
}
