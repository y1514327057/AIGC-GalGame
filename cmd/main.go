package main

import (
	"AICHAT/character"
	"AICHAT/config"
	"AICHAT/llm"
	"AICHAT/ollama"
	"AICHAT/router"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	config.InitConfig()
	//Init Llm
	if err := llm.InitSystemFormat(); err != nil {
		log.Fatalf("INIT LLM FAILED: %v", err)
	}
	//Init Ollama向量模型
	ollama.OllamaInit()
	//Init Deepseek总结模型
	llm.InitDsSummary()
	//Init Character
	if err := character.InitCharacterConfig(); err != nil {
		log.Fatalf("INIT CHARACTER FAILED:%v", err)
	}
	r := gin.Default()
	router.InitRouter(r)
	r.Run(":6666")
}
