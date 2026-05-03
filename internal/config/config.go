package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	// Server
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`

	// Database
	DatabaseURL string `mapstructure:"database_url"`

	// ChromaDB
	ChromaURL string `mapstructure:"chroma_url"`

	// LLM
	LLMBackend string `mapstructure:"llm_backend"`
	LLMModel   string `mapstructure:"llm_model"`

	// Embedding
	EmbedBackend string `mapstructure:"embed_backend"`
	EmbedModel   string `mapstructure:"embed_model"`

	// Ollama
	OllamaBaseURL string `mapstructure:"ollama_base_url"`

	// API Keys
	GeminiAPIKey    string `mapstructure:"gemini_api_key"`
	OpenAIAPIKey    string `mapstructure:"openai_api_key"`
	AnthropicAPIKey string `mapstructure:"anthropic_api_key"`

	// Auth
	JWTSecret            string `mapstructure:"jwt_secret"`
	JWTAccessExpireMin   int    `mapstructure:"jwt_access_expire_min"`
	JWTRefreshExpireDays int    `mapstructure:"jwt_refresh_expire_days"`

	// Paths
	UploadDir string `mapstructure:"upload_dir"`
	WatchDir  string `mapstructure:"watch_dir"`

	// Chunking
	ChunkSize    int `mapstructure:"chunk_size"`
	ChunkOverlap int `mapstructure:"chunk_overlap"`
}

func Load() (*Config, error) {
	v := viper.New()

	// Defaults
	v.SetDefault("host", "0.0.0.0")
	v.SetDefault("port", 8080)
	v.SetDefault("database_url", "file:data/archive_search.db")
	v.SetDefault("chroma_url", "http://localhost:8000")
	v.SetDefault("llm_backend", "ollama")
	v.SetDefault("llm_model", "")
	v.SetDefault("embed_backend", "ollama")
	v.SetDefault("embed_model", "nomic-embed-text")
	v.SetDefault("ollama_base_url", "http://localhost:11434")
	v.SetDefault("jwt_secret", "change-me-in-production")
	v.SetDefault("jwt_access_expire_min", 30)
	v.SetDefault("jwt_refresh_expire_days", 7)
	v.SetDefault("upload_dir", "data/uploads")
	v.SetDefault("watch_dir", "data/watch")
	v.SetDefault("chunk_size", 2000)
	v.SetDefault("chunk_overlap", 200)

	// Read .env.local file
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	_ = v.ReadInConfig() // ignore if missing

	v.SetConfigName(".env.local")
	_ = v.MergeInConfig() // override with local

	// Environment variables with ARCHIVE_ prefix
	v.SetEnvPrefix("ARCHIVE")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
