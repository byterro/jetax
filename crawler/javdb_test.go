package crawler

import (
	"fmt"
	"testing"
)

var testJavdbIDs = []string{
	"MIDV-018",  // 一般番号
	"SSIS-243",  // S1系列
	"STARS-011", // SOD系列
	// "HEYZO-1031", // HEYZO系列
	// "ABP-001",    // Prestige系列
	// "GANA-1910",  // MGS系列
	"MIUM-748", // 素人系列
}

func TestJavdbFetchMovie(t *testing.T) {
	c := JavdbCrawler{}
	for _, id := range testJavdbIDs {
		t.Run(id, func(t *testing.T) {
			res, err := c.FetchMovieInfo(id)
			if err != nil {
				t.Errorf("Error fetching %s: %v", id, err)
				return
			}
			if res.Title == "" {
				t.Errorf("%s: Title is empty", id)
			}
			// 演员可能为空，因为有一些影片没有演员信息
			if len(res.Actress) == 0 {
				fmt.Printf("Warning: %s has no actresses\n", id)
			}
			// javdb没有剧情描述，所以不检查Plot
			if len(res.Genre) == 0 {
				t.Errorf("%s: No genres found", id)
			}
			if res.Fanart == "" {
				t.Errorf("%s: No fanart image found", id)
			}
			// 日期可能为空
			if res.PublishDate == "" {
				fmt.Printf("Warning: %s has no publish date\n", id)
			}
			t.Logf("Fetched movie info for %s: %+#v", id, res)
		})
	}
}

func TestJavdbInvalidID(t *testing.T) {
	c := JavdbCrawler{}
	invalidIDs := []string{
		"",            // 空字符串
		"invalid-id",  // 无效格式
		"SIRO-99999",  // 不存在的番号
		"MIDV-999999", // 不存在的番号
	}

	for _, id := range invalidIDs {
		t.Run(id, func(t *testing.T) {
			res, err := c.FetchMovieInfo(id)
			if err == nil {
				t.Errorf("Expected error for invalid ID %s, got success with title: %s", id, res.Title)
			}
		})
	}
}
