package utils

import (
	"testing"
)

func TestGetFormattedIDSimple(t *testing.T) {
	// 加载配置
	if err := LoadIDConfig(`F:\code\jetax\config\id.yaml`); err != nil {
		t.Fatalf("加载ID配置失败: %v", err)
	}
	t.Logf("ID配置加载成功: %v", globalIDConfig)
	// 定义测试用例
	testCases := []struct {
		name       string
		id         string
		expectedID string
	}{
		{
			name:       "OLM格式",
			id:         "AOZ-048e",
			expectedID: "h_308aoz0048z",
		},
		{
			name:       "FSDSS格式",
			id:         "FSDSS-978",
			expectedID: "1fsdss00978",
		},
		{
			name:       "MIMK格式",
			id:         "MIMK-012",
			expectedID: "mimk00012",
		},
	}

	// 运行测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cid, dcid, err := ResolveQueryIDs(tc.id)

			// 检查错误
			if err != nil {
				t.Errorf("GetFormattedID(%q) 返回错误: %v", tc.id, err)
				return
			}
			t.Logf("获取的CID: %q, DCID: %q", cid, dcid)

		})
	}
}
