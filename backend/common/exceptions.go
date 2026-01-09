package common

import "errors"

var (
	ErrNotSupportOS    = errors.New("不支持该操作系统")
	ErrAgentNotConnect = errors.New("NMP客户端未连接")
)

var (
	ErrAgentNotFound = errors.New("找不到符合要求的Agent信息")
)
