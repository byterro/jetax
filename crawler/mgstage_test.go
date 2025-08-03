package crawler

import (
	"testing"
)

var testMGStageIDs = []string{
	"ABW-213", // 普通番号无前缀
}

func TestMGStageFetchMovie(t *testing.T) {
	c := MgstageCrawler{}
	for _, id := range testMGStageIDs {
		t.Run(id, func(t *testing.T) {
			res, err := c.FetchMovieInfo(id)
			if err != nil {
				t.Errorf("Error fetching %s: %v", id, err)
				return
			}
			t.Logf("Fetched movie info for %s: %+#v", id, res)
		})
	}
}

func TestMGStageInvalidID(t *testing.T) {
	c := MgstageCrawler{}
	invalidIDs := []string{
		"",               // 空字符串
		"invalid-id",     // 无效格式
		"SIRO-99999",     // 不存在的番号
		"300MIUM-999999", // 不存在的番号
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
