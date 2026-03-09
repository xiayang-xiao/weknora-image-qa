package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// ==========================================
// 配置结构定义
// ==========================================

// Config represents the application configuration
type Config struct {
	// Application configuration
	App AppConfig `yaml:"app" json:"app"`

	// LLM configurations
	LLM LLMConfig `yaml:"llm" json:"llm"`

	// Database configurations
	Database DatabaseConfig `yaml:"database" json:"database"`

	// Storage configurations
	Storage StorageConfig `yaml:"storage" json:"storage"`
}

// AppConfig represents application-level configuration
type AppConfig struct {
	// Application name
	Name string `yaml:"name" json:"name"`
	// HTTP server port
	Port int `yaml:"port" json:"port"`
	// Log level: debug, info, warn, error
	LogLevel string `yaml:"log_level" json:"log_level"`
}

// LLMConfig represents LLM-related configurations
type LLMConfig struct {
	// OCR configuration
	OCR OCRConfig `yaml:"ocr" json:"ocr"`

	// VLM configuration
	VLM VLMConfig `yaml:"vlm" json:"vlm"`

	// LLM configuration
	LLM LLMProviderConfig `yaml:"llm" json:"llm"`
}

// OCRConfig represents OCR service configuration
type OCRConfig struct {
	// Enable OCR
	Enabled bool `yaml:"enabled" json:"enabled"`

	// Provider type: "tesseract", "baidu", "aliyun", "custom"
	Provider string `yaml:"provider" json:"provider"`

	// API endpoint (if using remote service)
	APIURL string `yaml:"api_url" json:"api_url"`

	// API key (if required)
	APIKey string `yaml:"api_key" json:"api_key"`

	// API secret (if required)
	APISecret string `yaml:"api_secret" json:"api_secret"`

	// Custom configuration (provider-specific)
	Custom map[string]interface{} `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// VLMConfig represents VLM service configuration
type VLMConfig struct {
	// Enable VLM
	Enabled bool `yaml:"enabled" json:"enabled"`

	// Provider type: "openai", "qwen", "custom"
	Provider string `yaml:"provider" json:"provider"`

	// API endpoint
	APIURL string `yaml:"api_url" json:"api_url"`

	// API key
	APIKey string `yaml:"api_key" json:"api_key"`

	// Model name
	Model string `yaml:"model" json:"model"`

	// Default prompt for image captioning
	CaptionPrompt string `yaml:"caption_prompt" json:"caption_prompt"`

	// Default prompt for OCR (if using VLM for OCR)
	OCRPrompt string `yaml:"ocr_prompt" json:"ocr_prompt"`

	// Max tokens to generate
	MaxTokens int `yaml:"max_tokens" json:"max_tokens"`

	// Temperature (0-1)
	Temperature float64 `yaml:"temperature" json:"temperature"`

	// Custom configuration
	Custom map[string]interface{} `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// LLMProviderConfig represents LLM service configuration
type LLMProviderConfig struct {
	// Provider type: "openai", "qwen", "deepseek", "ollama", "custom"
	Provider string `yaml:"provider" json:"provider"`

	// API endpoint
	APIURL string `yaml:"api_url" json:"api_url"`

	// API key
	APIKey string `yaml:"api_key" json:"api_key"`

	// Model name
	Model string `yaml:"model" json:"model"`

	// Max tokens to generate
	MaxTokens int `yaml:"max_tokens" json:"max_tokens"`

	// Temperature (0-1)
	Temperature float64 `yaml:"temperature" json:"temperature"`

	// Top P sampling
	TopP float64 `yaml:"top_p" json:"top_p"`

	// System prompt
	SystemPrompt string `yaml:"system_prompt" json:"system_prompt"`

	// Custom configuration
	Custom map[string]interface{} `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// DatabaseConfig represents database configurations
type DatabaseConfig struct {
	// Vector database configuration
	Vector VectorDBConfig `yaml:"vector" json:"vector"`

	// Relational database configuration
	Relational RelationalDBConfig `yaml:"relational" json:"relational"`
}

// VectorDBConfig represents vector database configuration
type VectorDBConfig struct {
	// Database type: "postgres", "qdrant", "milvus", "elasticsearch", "weaviate"
	Type string `yaml:"type" json:"type"`

	// Connection host
	Host string `yaml:"host" json:"host"`

	// Connection port
	Port int `yaml:"port" json:"port"`

	// Database name
	Database string `yaml:"database" json:"database"`

	// Username
	Username string `yaml:"username" json:"username"`

	// Password
	Password string `yaml:"password" json:"password"`

	// Collection/table name
	Collection string `yaml:"collection" json:"collection"`

	// API key (if required)
	APIKey string `yaml:"api_key" json:"api_key"`

	// Use TLS
	UseTLS bool `yaml:"use_tls" json:"use_tls"`

	// Custom configuration
	Custom map[string]interface{} `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// RelationalDBConfig represents relational database configuration
type RelationalDBConfig struct {
	// Database type: "postgres", "mysql", "sqlite"
	Type string `yaml:"type" json:"type"`

	// Connection host
	Host string `yaml:"host" json:"host"`

	// Connection port
	Port int `yaml:"port" json:"port"`

	// Database name
	Database string `yaml:"database" json:"database"`

	// Username
	Username string `yaml:"username" json:"username"`

	// Password
	Password string `yaml:"password" json:"password"`

	// SQLite file path (if using SQLite)
	FilePath string `yaml:"file_path" json:"file_path"`

	// Custom configuration
	Custom map[string]interface{} `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// StorageConfig represents file storage configuration
type StorageConfig struct {
	// Storage type: "local", "minio", "cos", "tos", "s3"
	Type string `yaml:"type" json:"type"`

	// Base directory (for local storage)
	BaseDir string `yaml:"base_dir" json:"base_dir"`

	// Endpoint (for object storage)
	Endpoint string `yaml:"endpoint" json:"endpoint"`

	// Region
	Region string `yaml:"region" json:"region"`

	// Bucket name
	Bucket string `yaml:"bucket" json:"bucket"`

	// Access key
	AccessKey string `yaml:"access_key" json:"access_key"`

	// Secret key
	SecretKey string `yaml:"secret_key" json:"secret_key"`

	// Custom configuration
	Custom map[string]interface{} `yaml:"custom,omitempty" json:"custom,omitempty"`
}

// ==========================================
// 配置加载函数
// ==========================================

// LoadConfig loads configuration from a YAML file
func LoadConfig(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Expand environment variables in config
	cfg.expandEnvVars()

	// Set defaults
	cfg.setDefaults()

	return &cfg, nil
}

// expandEnvVars expands environment variables in string fields
func (c *Config) expandEnvVars() {
	// LLM configs
	c.LLM.OCR.APIURL = expandEnv(c.LLM.OCR.APIURL)
	c.LLM.OCR.APIKey = expandEnv(c.LLM.OCR.APIKey)
	c.LLM.OCR.APISecret = expandEnv(c.LLM.OCR.APISecret)

	c.LLM.VLM.APIURL = expandEnv(c.LLM.VLM.APIURL)
	c.LLM.VLM.APIKey = expandEnv(c.LLM.VLM.APIKey)

	c.LLM.LLM.APIURL = expandEnv(c.LLM.LLM.APIURL)
	c.LLM.LLM.APIKey = expandEnv(c.LLM.LLM.APIKey)

	// Database configs
	c.Database.Vector.Host = expandEnv(c.Database.Vector.Host)
	c.Database.Vector.Username = expandEnv(c.Database.Vector.Username)
	c.Database.Vector.Password = expandEnv(c.Database.Vector.Password)
	c.Database.Vector.APIKey = expandEnv(c.Database.Vector.APIKey)

	c.Database.Relational.Host = expandEnv(c.Database.Relational.Host)
	c.Database.Relational.Username = expandEnv(c.Database.Relational.Username)
	c.Database.Relational.Password = expandEnv(c.Database.Relational.Password)

	// Storage configs
	c.Storage.Endpoint = expandEnv(c.Storage.Endpoint)
	c.Storage.AccessKey = expandEnv(c.Storage.AccessKey)
	c.Storage.SecretKey = expandEnv(c.Storage.SecretKey)
}

// setDefaults sets default values for optional fields
func (c *Config) setDefaults() {
	if c.App.Name == "" {
		c.App.Name = "weknora-image-qa"
	}
	if c.App.Port == 0 {
		c.App.Port = 8080
	}
	if c.App.LogLevel == "" {
		c.App.LogLevel = "info"
	}

	if c.LLM.VLM.MaxTokens == 0 {
		c.LLM.VLM.MaxTokens = 512
	}
	if c.LLM.VLM.Temperature == 0 {
		c.LLM.VLM.Temperature = 0.7
	}
	if c.LLM.LLM.MaxTokens == 0 {
		c.LLM.LLM.MaxTokens = 2048
	}
	if c.LLM.LLM.Temperature == 0 {
		c.LLM.LLM.Temperature = 0.7
	}

	if c.Storage.Type == "" {
		c.Storage.Type = "local"
	}
	if c.Storage.BaseDir == "" {
		c.Storage.BaseDir = "./data/files"
	}
}

// expandEnv expands ${VAR} or $VAR in a string using environment variables
func expandEnv(s string) string {
	return os.Expand(s, func(key string) string {
		return os.Getenv(key)
	})
}

// GetDSN constructs a DSN (Data Source Name) for relational database
func (c *RelationalDBConfig) GetDSN() string {
	switch strings.ToLower(c.Type) {
	case "postgres":
		return fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			c.Host, c.Port, c.Username, c.Password, c.Database,
		)
	case "mysql":
		return fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.Username, c.Password, c.Host, c.Port, c.Database,
		)
	case "sqlite":
		if c.FilePath != "" {
			return c.FilePath
		}
		return "./data/weknora.db"
	default:
		return ""
	}
}
