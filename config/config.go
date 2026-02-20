package config

import (
	"log"

	"github.com/spf13/viper"
)

type DeepSeekLLM struct {
	SiliconflowApi   string `mapstructure:"siliconflow_api"`
	SiliconflowToken string `mapstructure:"siliconflow_token"`
	ModelName        string `mapstructure:"model_name"`
}
type OllamaLLM struct {
	Url string `mapstructure:"url"`
}

type Config struct {
	LLM    DeepSeekLLM `mapstructure:"deepseek"`
	Ollama OllamaLLM   `mapstructure:"ollama"`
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
