package utils

// C

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

// IDConfig 表示完整的ID配置项
type IDConfig struct {
	CID  string `yaml:"cid"`
	DCID string `yaml:"dcid"` // 嵌入 CIDS 结构体
	Spec map[string]struct {
		CID  string `yaml:"cid"`
		DCID string `yaml:"dcid"`
	} `yaml:"spec,omitempty"` // 特殊配置
}

var defaultIDConfig = IDConfig{
	CID:  "{id}-{number}",
	DCID: "{id}-{number}",
}

// IDConfigMap 存储所有ID配置
type IDConfigMap map[string]IDConfig

// 全局变量
var (
	globalIDConfig IDConfigMap
	idConfigMutex  sync.RWMutex

	// 预编译正则表达式
	idPattern    = regexp.MustCompile(`(?i)([A-Z]+)-?(\d+)([a-zA-Z]*)`)
	paddingRegex = regexp.MustCompile(`\{0padding:(\d+)\}`)
)

// LoadIDConfig 加载ID配置文件
func LoadIDConfig(yamlp string) error {
	data, err := os.ReadFile(yamlp)
	if err != nil {
		globalIDConfig = make(IDConfigMap) // 初始化为空配置
		return fmt.Errorf("无法读取ID配置文件: %w", err)
	}

	var idConfig IDConfigMap
	if err := yaml.Unmarshal(data, &idConfig); err != nil {
		globalIDConfig = make(IDConfigMap) // 初始化为空配置
		return fmt.Errorf("无法解析ID配置文件: %w", err)
	}

	idConfigMutex.Lock()
	globalIDConfig = idConfig
	idConfigMutex.Unlock()
	return nil
}

// applyIdFormat 格式化单个字段（CID或DCID）
func applyIdFormat(format, series string, number int, suffix string) string {
	if format == "" {
		return ""
	}

	// 处理{0padding:n}
	matches := paddingRegex.FindStringSubmatch(format)
	if len(matches) > 1 {
		padding, _ := strconv.Atoi(matches[1])
		paddedNumber := fmt.Sprintf("%0*d", padding, number)
		format = paddingRegex.ReplaceAllString(format, paddedNumber)
	}

	// 替换系列ID
	format = strings.ReplaceAll(format, "{id}", strings.ToLower(series))

	// 处理后缀 - 如果存在后缀则添加，否则移除占位符
	if suffix != "" {
		format = strings.ReplaceAll(format, "{suffix}", suffix)
	} else {
		format = strings.ReplaceAll(format, "{suffix}", "")
	}

	return format
}

// ResolveQueryIDs 根据ID获取对应的CID和DCID
func ResolveQueryIDs(id string) (cid, dcid string, err error) {
	// 解析ID
	series, number, suffix, err := ParseID(id)
	if series == "" || number == "" || err != nil {
		return "", "", fmt.Errorf("无效的ID格式: %s", id)
	}

	// 转换为大写查找配置
	config := getIdConfig(series)
	// 检查是否有特殊配置
	if len(config.Spec) > 0 {
		// 先尝试完整匹配（包含后缀）
		fullNumber := fmt.Sprintf("%s%s", number, suffix)
		if spec, hasSpec := config.Spec[fullNumber]; hasSpec {
			return spec.CID, spec.DCID, nil
		}

		// 再尝试只匹配数字部分
		if spec, hasSpec := config.Spec[number]; hasSpec {
			return spec.CID, spec.DCID, nil
		}
	}

	number_number, err := strconv.Atoi(number)
	if err != nil {
		return "", "", fmt.Errorf("无效的数字部分: %s", number)
	}
	// 使用标准配置格式化
	cid = applyIdFormat(config.CID, series, number_number, suffix)
	dcid = applyIdFormat(config.DCID, series, number_number, suffix)

	// 如果CID或DCID为空，使用默认格式
	if cid == "" || dcid == "" {
		return "", "", fmt.Errorf("无法生成CID或DCID: %s", id)
	}

	return cid, dcid, nil
}

// ParseID 解析ID，分离前缀、数字和后缀
func ParseID(id string) (series string, number string, suffix string, err error) {
	matches := idPattern.FindStringSubmatch(id)
	if len(matches) < 3 {
		return "", "", "", fmt.Errorf("invalid ID format: %s", id)
	}

	series = strings.ToUpper(matches[1])
	number = matches[2]

	// 捕获可能的后缀
	suffix = ""
	if len(matches) > 3 {
		suffix = strings.ToLower(matches[3])
	}

	return
}

func getIdConfig(prefix string) IDConfig {
	prefix = strings.ToUpper(prefix)
	idConfigMutex.RLock()
	defer idConfigMutex.RUnlock()
	// 检查globalIDConfig是否为nil
	if globalIDConfig == nil {
		return defaultIDConfig // 返回默认格式
	}
	if idconf, exists := globalIDConfig[prefix]; exists {
		return idconf
	}
	if defaultConf, exists := globalIDConfig["Default"]; exists {
		return defaultConf
	}
	return defaultIDConfig // 返回默认格式
}
