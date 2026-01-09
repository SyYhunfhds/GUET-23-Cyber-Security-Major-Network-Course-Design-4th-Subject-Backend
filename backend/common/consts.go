package common

const (
	// FetchMaxSize 获取历史消息的条数, 最大为50; LLM上下文截断和历史消息获取均依赖该常量
	FetchMaxSize = 50

	BudgetMaxToken = 8192
)
