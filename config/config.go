package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

// FileConfig 文件相关配置
type FileConfig struct {
	YamlFolder     string `yaml:"yaml_folder"`
	SubtitleFolder string `yaml:"subtile_folder"`
}

// CookieConfig Cookie 相关配置
type CookieConfig struct {
	Amazon string `yaml:"amazon"`
}

// ProxyConfig 代理相关配置
type ProxyConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// Config 总配置结构
type Config struct {
	File   FileConfig   `yaml:"file"`
	Cookie CookieConfig `yaml:"cookie"`
	Proxy  ProxyConfig  `yaml:"proxy"`
}

// ParseConfig 解析配置文件
func ParseConfig(configPath string) (*Config, error) {
	// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("配置文件不存在: %s", configPath)
	}

	// 读取文件内容
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析 YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("YAML 解析失败: %v", err)
	}

	return &config, nil
}

// GetConfig 获取默认配置的便捷函数
func GetConfig() (*Config, error) {
	return ParseConfig("config/conf.yaml")
}

// GetConfigFromPath 从指定路径获取配置
func GetConfigFromPath(path string) (*Config, error) {
	return ParseConfig(path)
}

// IsEmpty 检查配置是否为空
func (c *Config) IsEmpty() bool {
	return c.File.YamlFolder == "" &&
		c.File.SubtitleFolder == "" &&
		c.Cookie.Amazon == "" &&
		c.Proxy.Host == "" &&
		c.Proxy.Port == 0
}

// GetProxyURL 获取代理 URL
func (c *Config) GetProxyURL() string {
	if c.Proxy.Host == "" {
		return ""
	}
	if c.Proxy.Port == 0 {
		return c.Proxy.Host
	}
	return fmt.Sprintf("%s:%d", c.Proxy.Host, c.Proxy.Port)
}
