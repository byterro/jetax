package crawler_test

import (
	"fmt"
	"jetax/crawler"
	"testing"
)

// TestData 测试数据结构
type TestData struct {
	ID          string
	ExpectTitle bool // 是否期望有标题
	Description string
}

// 测试数据集合
var testCases = []TestData{
	{"SONE-009", true, "普通测试案例"},
	// 可以根据需要添加更多测试案例
}

// 创建自定义测试解析函数
var testResolver = func(id string) (string, string, error) {
	if id == "SONE-009" {
		return "sone00009", "sone009", nil
	}
	return "", "", fmt.Errorf("未知ID: %s", id)
}

// 注释掉的ID列表，可以根据需要启用
var additionalTestIDs = []string{
	"CJOD-374", "CLOT-028", "CRNX-123", "CSCT-005",
	"DANDY-931", "DASD-791", "DASS-426", "DLDSS-154",
	// "DVAJ-598", "EBOD-911", "EKDV-731", "EMOT-025",
	// "EYAN-181", "FNS-038", "FSDSS-913", "GOJU-261",
	// "GVH-712", "HMN-663", "HSODA-061", "IPIT-026",
	// "IPX-122", "IPZZ-033", "JUFE-542", "JUL-111",
	// "JUR-159", "KATU-094", "LULU-010", "MADM-166",
	// "MDTM-743", "MEYD-399", "MFYD-001", "MIAA-003",
	// "MIAB-009", "MIDA-002", "MIDE-508", "MIDV-004",
	// "MIMK-052", "MIRD-177", "MISM-088", "MKMP-220",
	// "MUKC-017", "MVSD-344", "MXGS-1093", "NACR-534",
	// "NGOD-184", "NHDTB-192", "NHDTC-022", "NIMA-007",
	// "NNPJ-318", "NPJS-002", "OLM-048", "OMHD-005",
	// "PFES-002", "PPPD-637", "PPPE-008", "PRED-044",
	// "RBD-916", "RBK-012", "REAL-917", "SAME-001",
	// "SDMF-006", "SGKI-010", "SHKD-801", "SONE-001",
	// "SORA-439", "SSIS-001", "SSPD-142", "STARS-006",
	// "START-004", "TYSF-024", "URE-042", "WAAA-004",
	// "WANZ-725", "XRW-457",
}

func TestFanzaFetchMovieInfo(t *testing.T) {
	// 使用测试解析函数创建爬虫
	crawler := crawler.NewFanzaCrawler(testResolver)
	for _, testCase := range testCases {
		t.Run(testCase.ID, func(t *testing.T) {
			validateMovieInfo(t, crawler, testCase)
		})
	}
}

// validateMovieInfo 验证电影信息的辅助函数
func validateMovieInfo(t *testing.T, c *crawler.FanzaCrawler, testCase TestData) {
	t.Logf("Testing %s: %s", testCase.ID, testCase.Description)

	result, err := c.FetchMovieInfo(testCase.ID)
	if err != nil {
		t.Errorf("FetchMovieInfo failed for %s: %v", testCase.ID, err)
		return
	}

	// 验证标题
	if testCase.ExpectTitle {
		if result.Title == "" {
			t.Errorf("Expected title but got empty string for %s", testCase.ID)
		} else {
			t.Logf("✓ Title: %s", result.Title)
		}
	}
	// 记录警告（非错误）
	if len(result.Actress) == 0 {
		t.Logf("⚠ Warning: No actress found for %s", testCase.ID)
	} else {
		t.Logf("✓ Actress: %v", result.Actress)
	}

	if result.Fanart == "" {
		t.Logf("⚠ Warning: No fanart found for %s", testCase.ID)
	} else {
		t.Logf("✓ Fanart: %s", result.Fanart)
	}

	if result.Poster == "" {
		t.Logf("⚠ Warning: No poster found for %s", testCase.ID)
	} else {
		t.Logf("✓ Poster: %s", result.Poster)
	}
	if result.Thumb == "" {
		t.Logf("⚠ Warning: No thumb found for %s", testCase.ID)
	} else {
		t.Logf("✓ Thumb: %s", result.Thumb)
	}

	if result.PublishDate == "" {
		t.Logf("⚠ Warning: No publish date found for %s", testCase.ID)
	} else {
		t.Logf("✓ Publish Date: %s", result.PublishDate)
	}

	if result.Duration == "" {
		t.Logf("⚠ Warning: No duration found for %s", testCase.ID)
	} else {
		t.Logf("✓ Duration: %s", result.Duration)
	}

	if result.ExtraFanart == nil {
		t.Logf("⚠ Warning: No extra fanart found for %s", testCase.ID)
	} else {
		t.Logf("✓ Extra Fanart: %v", result.ExtraFanart)
	}
}

// TestFanzaFetchMovieInfoBatch 批量测试（可选）
func TestFanzaFetchMovieInfoBatch(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping batch test in short mode")
	}

	crawler := &crawler.FanzaCrawler{}
	successCount := 0

	for _, id := range additionalTestIDs {
		t.Run("batch_"+id, func(t *testing.T) {
			result, err := crawler.FetchMovieInfo(id)
			if err != nil {
				t.Logf("❌ Failed to fetch %s: %v", id, err)
				return
			}
			if result.Title != "" {
				successCount++
				t.Logf("✓ Successfully fetched %s", id)
			} else {
				t.Logf("⚠ Fetched %s but missing title", id)
			}
		})
	}

	t.Logf("Batch test completed: %d successful out of %d total", successCount, len(additionalTestIDs))
}
