package config

import (
	"log"

	"github.com/spf13/viper"
)

type LLMConfig struct {
	Active   string         `mapstructure:"active"`
	DeepSeek DeepSeekConfig `mapstructure:"deepseek"`
	Ollama   OllamaConfig   `mapstructure:"ollama"`
	Qwen     QwenConfig     `mapstructure:"qwen"`
}
type DeepSeekConfig struct {
	SiliconflowApi   string `mapstructure:"siliconflow_api"`
	SiliconflowToken string `mapstructure:"siliconflow_token"`
	ModelName        string `mapstructure:"model_name"`
}
type OllamaConfig struct {
	ChatUrl   string `mapstructure:"chat_url,omitempty"`
	BaseUrl   string `mapstructure:"base_url,omitempty"`
	Token     string `mapstructure:"token,omitempty"`
	ModelName string `mapstructure:"model_name,omitempty"`
}
type QwenConfig struct {
	ApiKey    string `mapstructure:"api_key"`
	ModelName string `mapstructure:"model_name"`
	BaseUrl   string `mapstructure:"base_url"`
}

type Config struct {
	LLM LLMConfig `mapstructure:"llm"`
}

var Cfg *Config

func InitConfig() {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}
	if err := v.Unmarshal(&Cfg); err != nil {
		log.Fatalf("解析配置失败: %v", err)
	}
}
