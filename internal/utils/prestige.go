package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// 主要用来获取一些prestige 的高清fanart
func GetPrestigeFanart(number string) string {
	// 处理番号格式
	number_lower := strings.ToLower(number)
	nums := strings.Split(number_lower, "-")
	if len(nums) != 2 {
		return ""
	}
	numI, err := strconv.Atoi(nums[1])
	if err != nil {
		return ""
	}
	if nums[0] == "abw" && numI < 280 {
		rurl := fmt.Sprintf("https://www.prestige-av.com/api/media/goods/prestige/%s/%s/pb_%s.jpg", nums[0], nums[1], number_lower)
		imgW, _ := getImgSize(rurl)
		if imgW >= 800 {
			return rurl
		}
	}

	return ""

}
