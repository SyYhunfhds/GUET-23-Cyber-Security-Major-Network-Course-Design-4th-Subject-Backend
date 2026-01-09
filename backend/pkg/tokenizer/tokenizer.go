package tokenizer

import (
	"fmt"

	"github.com/pkoukk/tiktoken-go"
	"github.com/tmc/langchaingo/llms"
)

// GetTokenCount 计算单条文本的Token数量
func GetTokenCount(text string) int {
	// 硅谷流动模型大多兼容cl100k_base编码方式
	encoding := "cl100k_base"
	tke, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		return len(text) / 4 // 降级处理, 粗略计算
	}

	token := tke.Encode(text, nil, nil)
	return len(token)
}

// GetMessageTokenCount 计算对话历史的Token总数
func GetMessageTokenCount(messages []llms.MessageContent) int {
	total := 0
	for _, msg := range messages {
		for _, part := range msg.Parts {
			if textPart, ok := part.(llms.TextContent); ok {
				total += GetTokenCount(textPart.Text)
			}
		}
		total += 4 //每条消息的额外开销
	}
	total += 3 // Prompt的结尾开销
	return total
}

// PrepareAnalysisPrompt JSON字符串过大时粗暴截断
//
// 生产环境中建议按JSON结构进行截断, 分段分析
func PrepareAnalysisPrompt(jsonRaw string, maxBudget int) string {
	tokenCount := GetTokenCount(jsonRaw)

	if tokenCount <= maxBudget {
		return jsonRaw
	}

	// 如果超了，这里可以做逻辑处理：
	// 1. 尝试压缩 JSON（去掉空格和换行）
	// 2. 或者只截取部分字段
	fmt.Printf("警告：JSON 过大 (%d tokens)，正在执行截断...\n", tokenCount)

	// 简单的硬截断（生产环境建议按 JSON 结构解析后裁剪数组）
	return jsonRaw[:len(jsonRaw)/2] // 仅作演示
}
