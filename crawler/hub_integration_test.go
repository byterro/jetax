package crawler

import (
	"log/slog"
	"os"
	"testing"
	"time"
)

// 集成测试 - 使用真实的爬虫和网络请求
func TestScrapeMovie_RealScenarios(t *testing.T) {
	// 跳过短时间测试，避免频繁网络请求
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// 创建真实的 CrawlHub
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	hub := NewCrawlHub(logger)

	// 测试用例 - 使用真实存在的影片编号
	testCases := []struct {
		name         string
		number       string
		expectFields []string // 期望能够获取到的字段
		timeout      time.Duration
	}{
		// {
		// 	name:         "MIDV",
		// 	number:       "MIDV-156",
		// 	expectFields: []string{"title"},
		// 	timeout:      30 * time.Second,
		// },
		{
			name:         "MIMK",
			number:       "MIMK-163",
			expectFields: []string{"title"},
			timeout:      180 * time.Second,
		},
		// {
		// 	name:         "PRED",
		// 	number:       "PRED-305",
		// 	expectFields: []string{"title"},
		// 	timeout:      30 * time.Second,
		// },
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			movie, err := hub.ScrapeMovie(tc.number)
			// 验证基本结果
			if err != nil {
				t.Logf("Warning: ScrapeMovie returned error: %v", err)
				// 不直接失败，因为网络问题可能导致错误
			}

			// 验证 DvdID 设置正确
			if movie.DvdID != tc.number {
				t.Errorf("Expected DvdID %s, got %s", tc.number, movie.DvdID)
			}

			// 检查期望的字段
			for _, field := range tc.expectFields {
				if !movie.IsFieldFilled(field) {
					t.Logf("Warning: Expected field %s to be filled, but it's empty", field)
					// 只是警告，不失败测试，因为网站可能没有这个数据
				}
			}

			// 打印实际获取的数据用于调试
			t.Logf("Movie data for %s:", tc.number)
			t.Logf("RES %#+v", movie)
		})
	}

}

// 测试网站可用性
func TestCrawlerAvailability_Real(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	hub := NewCrawlHub(logger)

	// 检查各个爬虫是否可用
	testNumbers := map[string]string{
		"fanza":   "IPX-001",
		"javdb":   "SSIS-001",
		"javbus":  "SSIS-001",
		"mgstage": "LUXU-1111", // 使用短编号
	}

	for site, number := range testNumbers {
		t.Run(site, func(t *testing.T) {
			crawler, exists := hub.Crawlers[site]
			if !exists {
				t.Fatalf("Crawler %s not found", site)
			}

			// 尝试获取数据
			movie, err := crawler.FetchMovieInfo(number)

			if err != nil {
				t.Logf("Warning: %s crawler failed: %v", site, err)
				return
			}

			t.Logf("%s crawler working - Title: %s", site, movie.Title)

			// 基本验证
			if movie.Title == "" && movie.Plot == "" && len(movie.Actress) == 0 {
				t.Logf("Warning: %s crawler returned empty data", site)
			}
		})
	}
}
