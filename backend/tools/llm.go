package tools

import (
	"backend/core"

	"github.com/tmc/langchaingo/llms/openai"
)

var llm *openai.LLM

func NewLLM(conf *core.Config) *openai.LLM {
	if llm != nil {
		return llm
	}
	var err error
	llm, err = openai.New(
		openai.WithBaseURL(conf.API.BaseURL),
		openai.WithToken(conf.API.APIKey),
		openai.WithModel(conf.API.ModelName),
	)
	if err != nil {
		panic("LLM实例初始化失败")
	}

	return llm
}
