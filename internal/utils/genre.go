package utils

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

var (
	genreMap  map[string]string
	genreMu   sync.RWMutex
	genreOnce sync.Once
)

// InitGenreConfig 初始化配置（单例模式）
func InitGenreConfig(path string) error {
	var err error
	genreOnce.Do(func() {
		err = loadGenreMapInternal(path)
	})
	return err
}

// TranslateGenre 替换并过滤标签
func TranslateGenre(genres []string) []string {
	if len(genres) == 0 {
		return nil
	}

	// 预分配容量，减少内存分配
	result := make([]string, 0, len(genres))

	for _, genre := range genres {
		key := strings.TrimSpace(genre)
		if key == "" {
			continue // 跳过空字符串
		}

		if translation, ok := getGenreTranslation(key); ok {
			if translation == "删除" {
				continue // 跳过标记为删除的标签
			}
			result = append(result, translation)
		} else {
			result = append(result, key)
		}
	}

	return result
}

func loadGenreMapInternal(path string) error {
	if path == "" {
		return fmt.Errorf("genre配置文件路径不能为空")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("读取genre配置文件失败 %s: %w", path, err)
	}

	var config struct {
		Genre map[string]string `yaml:"genre"`
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("解析genre配置文件失败 %s: %w", path, err)
	}

	if config.Genre == nil {
		return fmt.Errorf("genre配置文件格式错误，缺少genre字段: %s", path)
	}

	genreMu.Lock()
	genreMap = config.Genre
	genreMu.Unlock()

	return nil
}

// getGenreTranslation 获取标签翻译（线程安全）
func getGenreTranslation(key string) (string, bool) {
	genreMu.RLock()
	defer genreMu.RUnlock()

	if genreMap == nil {
		return "", false
	}

	val, ok := genreMap[key]
	return val, ok
}
