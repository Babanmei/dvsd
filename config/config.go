package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 全局配置结构
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Plugin   PluginConfig   `yaml:"plugin"`
	Hardware HardwareConfig `yaml:"hardware"`
	Data     DataConfig     `yaml:"data"`
	Logging  LoggingConfig  `yaml:"logging"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"` // debug, release, test
}

// PluginConfig 插件配置
type PluginConfig struct {
	Directory     string `yaml:"directory"`
	AutoLoad      bool   `yaml:"auto_load"`
	MaxConcurrent int    `yaml:"max_concurrent"`
}

// HardwareConfig 硬件配置
type HardwareConfig struct {
	DeviceType string `yaml:"device_type"`
	Channels   int    `yaml:"channels"`
	SampleRate int    `yaml:"sample_rate"`
}

// DataConfig 数据配置
type DataConfig struct {
	BufferSize  int    `yaml:"buffer_size"`
	StoragePath string `yaml:"storage_path"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
	Level    string `yaml:"level"`
	Format   string `yaml:"format"`
	Output   string `yaml:"output"`
	FilePath string `yaml:"file_path"`
}

var globalConfig *Config

// Load 加载配置文件
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	globalConfig = &cfg
	return &cfg, nil
}

// Get 获取全局配置
func Get() *Config {
	return globalConfig
}

// GetAddr 获取服务器地址
func (c *ServerConfig) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
