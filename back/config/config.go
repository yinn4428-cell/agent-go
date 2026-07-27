package config

import (
	"gopkg.in/yaml.v3"
	"io/ioutil"
)

// config 总配置文件
type Config struct {
	System       System       `yaml:"system"`
	Logger       Logger       `yaml:"logger"`
	Mysql        Mysql        `yaml:"mysql"`
	LLM          LLM          `yaml:"llm"`
	Embedding    Embedding    `yaml:"embedding"`
	Qdrant       Qdrant       `yaml:"qdrant"`
	KnowledgeRAG KnowledgeRAG `yaml:"knowledge"`
}

// 系统配置
type System struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Env  string `yaml:"env"`
}

// logger日志
type Logger struct {
	Level        string `yaml:"level"`
	Prefix       string `yaml:"prefix"`
	Director     string `yaml:"director"`
	ShowLine     bool   `yaml:"showLine"`
	LogInConsole bool   `yaml:"logInConsole"`
}

// mysql配置
type Mysql struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	DB       string `yaml:"db"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	LogLevel string `yaml:"log_level"`
	Charset  string `yaml:"charset"`
	MaxIdle  int    `yaml:"max_idle"`
	MaxOpen  int    `yaml:"max_open"`
}

type LLM struct {
	OpenaiModel    string `yaml:"openai_model"`
	OpenaiKey      string `yaml:"openai_key"`
	OpenaiEndpoint string `yaml:"openai_endpoint"`
}

type Embedding struct {
	EmbeddingModel string `yaml:"embedding_model"`
	EmbeddingKey   string `yaml:"embedding_key"`
	EmbeddingURL   string `yaml:"embedding_url"`
}

type Qdrant struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type KnowledgeRAG struct {
	AccessKeyId     string `yaml:"access_key_id"`
	AccessKeySecret string `yaml:"access_key_secret"`
	WorkspaceId     string `yaml:"workspace_id"`
}

//var Config *config

func ConfigInit(path string) (*Config, error) {
	yamlFile, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	err = yaml.Unmarshal(yamlFile, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
