package utils_test

import (
	"jetax/internal/utils"
	"testing"
)

// 测试GetBigPicByAmazon函数
func TestGetBigPicByAmazon(t *testing.T) {
	testCases := []struct {
		name          string
		originalTitle string
		actor         []string
	}{
		{
			name:          "IPZZ",
			originalTitle: "唇が溶けるほどのベロキス性交",
			actor:         []string{"河合あすな"},
		},
		// {
		// 	name:          "SONE",
		// 	originalTitle: "最強ヒロインの素顔とリアルセックスが見たい!筋書きなしで性欲のままに何度もずっと求め合うエロくて生々しい2泊3日SEXデート",
		// 	actor:         []string{"瀬戸環奈"},
		// },
		// {
		// 	name:          "MIMK",
		// 	originalTitle: "ウチの弟マジでデカイんだけど見にこない？ 同人フロアで3冠達成！超大ヒット作品を再・実写化！",
		// 	actor:         []string{"宍戸里帆", "沙月恵奈", "春陽モカ"},
		// },
		// {
		// 	name:          "MIDE",
		// 	originalTitle: "PREMIUM V.I.P 3大メーカー専属美女共演ハーレム 240分Special",
		// 	actor:         []string{"山岸逢花", "岬ななみ", "藍芽みずき"},
		// },
		// {
		// 	name:          "onez",
		// 	originalTitle: "メガネで地味な美少女の理性が吹き飛ぶ濃密な接吻と中出し性行為",
		// 	actor:         []string{"佐々波綾"},
		// },
		// {
		// 	name:          "onez",
		// 	originalTitle: "120%肯定カノジョ VOL.04 優し過ぎる恋人のんと、超絶倫で超早漏な僕の射精しまくり同棲性活",
		// 	actor:         []string{"野々浦暖"},
		// },
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := utils.GetBigPicByAmazon(tc.originalTitle, tc.actor)
			t.Log("GetBigPicByAmazon result:", result)

			// 检查是否符合预期（是否返回非空URL）
			if result == "" {
				t.Errorf("GetBigPicByAmazon(%q, %q) fail",
					tc.originalTitle, tc.actor)
			}
		})
	}
}
