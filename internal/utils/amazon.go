package utils

import (
	"fmt"
	"jetax/reqx"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"strings"

	"slices"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
	"golang.org/x/text/transform"
	"golang.org/x/text/width"
)

var acookie string

// SetAmazonCookie 设置Amazon cookie
func SetAmazonCookie(cookie string) {
	acookie = cookie
}

var (
	debugMode = false
	logger    *slog.Logger
)

var titleRe = regexp.MustCompile(`【.*】`)

func init() {
	if debugMode {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}
}

// DebugLog 输出debug日志
func DebugLog(msg string, args ...any) {
	if debugMode {
		logger.Debug(msg, args...)
	}
}

func GetBigPicByAmazon(title string, actors []string) string {
	// 这里的标题已经是与处理过并且没有演员名字后缀的了
	if title == "" || len(actors) == 0 {
		return ""
	}
	titleL := []string{title}
	actors = SplitMutinameActor(actors) // 确保演员名字被正确拆分
	maxSearches := 3
	searchCount := 0

	for len(titleL) > 0 && searchCount < maxSearches {
		// 从队列前端取出搜索标题（FIFO - First In First Out）
		title := titleL[0]
		DebugLog("开始搜索图片", "title", title)
		titleL = slices.Delete(titleL, 0, 1) // pop front
		searchCount++
		DebugLog("当前搜索标题列表", "titles", titleL)

		result, _ := searchAmazonForImage(title, actors)
		if result != "" {
			return result
		}

		DebugLog("没有找到图片，尝试分割标题", "title", title)
		if result == "" && len(titleL) < 10 {
			// 按标点符号切分标题，添加到搜索列表
			punctuationSplits := regexp.MustCompile(`[、。！？：；，．～・＋\s\-\+]+`).Split(title, -1)
			DebugLog("标题分割结果", "splits", punctuationSplits)
			for _, word := range punctuationSplits {
				word = strings.TrimSpace(word)
				if word != "" && !contains(titleL, word) &&
					((len(word) > 8) || (len(word) > 4 && !isAlnumStr(word))) &&
					!slices.Contains(actors, word) {
					DebugLog("添加新搜索标题", "titles", word)
					titleL = append(titleL, word)
				}
			}

			DebugLog("新的搜索列表", "titles", titleL)
		}

	}

	return ""
}

// searchAmazonForImage 在Amazon搜索图片的核心逻辑,一次只搜索一个标题
func searchAmazonForImage(title string, actors []string) (string, error) {
	// 构建搜索URL
	// searchQuery := url.QueryEscape(url.QueryEscape(strings.ReplaceAll(searchTitle, "&", " ") + " [DVD]"))
	// searchURL := "https://www.amazon.co.jp/black-curtain/save-eligibility/black-curtain?returnUrl=/s?k=" +
	// 	searchQuery + "&ref=nb_sb_noss"
	titleKeywords := strings.ReplaceAll(title, "&", " ")
	// 默认的搜索尝试
	searchURL := formatAmazonUrl(titleKeywords)
	DebugLog("开始默认搜索", "url", searchURL)
	hnode, err := reqx.FetchHTMLNode(searchURL, reqx.WithCookies(map[string]string{"cookie": acookie}))
	if err != nil || hnode == nil {
		return "", fmt.Errorf("无法获取搜索结果页面，可能是网络问题或页面结构变化: %v", err)
	}
	if res := parseSearchResults(hnode, actors, title); res != "" {
		DebugLog("默认搜索结果找到图片", "url", res)
		return res, nil
	}

	// 尝试加上[DVD] 的搜索结果
	searchURL = formatAmazonUrl(titleKeywords + " [DVD]")
	DebugLog("开始限定DVD搜索", "url", searchURL)
	hnode, err = reqx.FetchHTMLNode(searchURL, reqx.WithCookies(map[string]string{"cookie": acookie}))
	if err != nil || hnode == nil {
		return "", fmt.Errorf("无法获取搜索结果页面，可能是网络问题或页面结构变化: %w", err)
	}
	if res := parseSearchResults(hnode, actors, title); res != "" {
		DebugLog("限定DVD搜索找到图片", "url", res)
		return res, nil
	}

	// 如果还是没有，尝试加上 演员名字来搜索
	// 为每个演员创建组合搜索标题

	for _, actor := range actors {
		searchURL := formatAmazonUrl(fmt.Sprintf("%s %s", titleKeywords, actor))
		DebugLog("开始限定Actor搜索", "url", searchURL)
		hnode, err = reqx.FetchHTMLNode(searchURL, reqx.WithCookies(map[string]string{"cookie": acookie}))
		if err != nil || hnode == nil {
			return "", fmt.Errorf("无法获取搜索结果页面，可能是网络问题或页面结构变化 %w", err)
		}
		if res := parseSearchResults(hnode, actors, title); res != "" {
			DebugLog("限定Actor搜索找到图片", "url", res)
			return res, nil
		}
	}
	return "", nil

	// 解析搜索结果页面
	// return parseSearchResults(hnode, actors, title), nil
}

// parseSearchResults 解析搜索结果页面
func parseSearchResults(hnode *html.Node, actors []string, title string) string {
	if hnode == nil {
		return ""
	}

	// 半角字符转换
	titleHalf := convertHalf(title)

	// 解析商品卡片并分类结果
	actorResults, titleResults := extractAndCategorizeProducts(hnode, titleHalf, actors)
	DebugLog("解析商品卡片结果", "actor 结果数量 ", len(actorResults), "title 匹配数量", len(titleResults))

	// 处理演员匹配的结果
	if len(actorResults) > 0 {
		if bestURL := findBestActorResult(actorResults); bestURL != "" {
			return bestURL
		}
	}

	// 处理标题匹配的结果（深度检查）
	if result := checkTitleResultsInDetail(titleResults, actors); result != "" {
		return result
	}

	return ""
}

// ProductInfo 商品信息结构
type ProductInfo struct {
	Version   string
	Title     string
	ImageURL  string
	DetailURL string
}

// extractAndCategorizeProducts 提取并分类商品
func extractAndCategorizeProducts(hnode *html.Node, titleHalf string, actors []string) (map[string]string, [][]string) {
	actorResults := make(map[string]string)
	titleResults := make([][]string, 0)

	// 查找商品卡片
	picCards := htmlquery.Find(hnode, `//div[@class="a-section a-spacing-base"]`)

	for _, card := range picCards {
		product := extractProductInfo(card)
		if !isValidProduct(product) {
			continue
		}

		// 处理标题匹配
		if isProductTitleMatch(product, titleHalf) {
			cleanURL := cleanImageURL(product.ImageURL)
			fullDetailURL := "https://www.amazon.co.jp" + product.DetailURL

			// 检查演员匹配, 有时候链接里面会包含演员信息。
			if isActorMatch(fullDetailURL, product.Title, actors) {
				actorResults[fullDetailURL] = cleanURL

				// 优先返回高质量非写真图片
				if result := checkImmediateReturn(cleanURL, product.Title); result != "" {
					return map[string]string{fullDetailURL: result}, titleResults
				}
			} else {
				// 添加到标题匹配结果
				titleResults = append(titleResults, []string{cleanURL, fullDetailURL})
			}
		}
	}

	return actorResults, titleResults
}

// extractProductInfo 从商品卡片提取信息
func extractProductInfo(card *html.Node) ProductInfo {
	var product ProductInfo

	// 提取版本（DVD等）
	if nodes := htmlquery.Find(card, `div//a[contains(@class, "a-link-normal") and contains(@class, "s-underline-text") and contains(@class, "a-text-bold")]/text()`); len(nodes) > 0 {
		product.Version = htmlquery.InnerText(nodes[0])
	}

	// 提取标题
	if nodes := htmlquery.Find(card, `div//h2[@class="a-size-base-plus a-spacing-none a-color-base a-text-normal"]/span`); len(nodes) > 0 {
		product.Title = htmlquery.InnerText(nodes[0])
	}

	// 提取图片URL
	if nodes := htmlquery.Find(card, `div//div[@class="a-section aok-relative s-image-square-aspect"]/img/@src`); len(nodes) > 0 {
		product.ImageURL = htmlquery.InnerText(nodes[0])
	}

	// 提取详情页URL
	if nodes := htmlquery.Find(card, `div//a[@class="a-link-normal s-no-outline"]/@href`); len(nodes) > 0 {
		product.DetailURL = htmlquery.InnerText(nodes[0])
	}

	return product
}

// isValidProduct 检查商品数据是否有效
func isValidProduct(product ProductInfo) bool {
	return product.Version != "" && product.ImageURL != "" && product.Title != "" && product.DetailURL != "" &&
		(product.Version == "DVD" || product.Version == "Software Download") && strings.HasSuffix(product.ImageURL, ".jpg")
}

// isProductTitleMatch 检查商品标题是否匹配
func isProductTitleMatch(product ProductInfo, titleHalf string) bool {
	// 清理标题
	picTitleHalf := handleTitle(product.Title)
	// 判断标题是否匹配，处理空串情况
	if titleHalf == "" {
		return false
	}

	// 计算要匹配的标题长度
	titleHalfLen := min(15, len(titleHalf))
	return strings.Contains(picTitleHalf, titleHalf[:titleHalfLen])
}

// isActorMatch 检查是否匹配演员
func isActorMatch(detailURL, title string, actors []string) bool {
	unescapedDetailURL, _ := url.QueryUnescape(detailURL)
	picTitleHalf := handleTitle(title)

	// 构建临时标题用于检查演员匹配
	tempTitle := ""
	if tempMatches := regexp.MustCompile(`(.+)keywords=`).FindStringSubmatch(unescapedDetailURL); len(tempMatches) > 1 {
		tempTitle = tempMatches[1] + picTitleHalf
	} else {
		tempTitle = unescapedDetailURL + picTitleHalf
	}

	// 检查是否包含任何一个演员
	for _, actor := range actors {
		if strings.Contains(tempTitle, actor) {
			return true
		}
	}
	return false
}

// checkImmediateReturn 检查是否应该立即返回结果
func checkImmediateReturn(cleanURL, title string) string {
	imgWidth, _ := getImgSize(cleanURL)
	if imgWidth > 600 || imgWidth == 0 {
		// 找到写真以外的图片时立即返回
		if !strings.Contains(title, "写真付き") {
			return cleanURL
		}
	}
	return ""
}

// findBestActorResult 在演员匹配结果中找到最佳图片
func findBestActorResult(actorResults map[string]string) string {
	maxWidth := 0
	bestURL := ""

	for _, imgURL := range actorResults {
		width, _ := getImgSize(imgURL)
		// 避免使用小图和截短的图(排除1758/1759尺寸)
		if (width >= 1770 || (width > 600 && width < 1750)) && width > maxWidth {
			maxWidth = width
			bestURL = imgURL
		}
	}

	return bestURL
}

// checkTitleResultsInDetail 深度检查标题匹配结果
func checkTitleResultsInDetail(titleResults [][]string, actors []string) string {
	// 当搜索结果命中了标题，没有命中演员时，尝试去详情页获取演员信息
	bestUrl := ""
	bestWidth := 0
	if len(titleResults) <= 20 {
		DebugLog("深度检查标题匹配结果", "数量", len(titleResults))
		for i := range len(titleResults) {
			result := titleResults[i]
			imgURL, detailURL := result[0], result[1]

			// 标准化详情页URL
			detailURL = normalizeDetailURL(detailURL)
			DebugLog("检查详情页", "detailURL", detailURL, "imgURL", imgURL)

			// 检查详情页中的演员信息
			if checkActorsInDetailPage(detailURL, actors) {
				imgWidth, _ := getImgSize(imgURL)

				if (imgWidth >= 1770 || (imgWidth > 600 && imgWidth < 1750)) && imgWidth > bestWidth {
					bestUrl = imgURL
					bestWidth = imgWidth
				}
			}
		}
	}
	return bestUrl
}

// normalizeDetailURL 标准化详情页URL
func normalizeDetailURL(detailURL string) string {
	// 提取商品ID
	if idMatches := regexp.MustCompile(`/dp/([^/]+)`).FindStringSubmatch(detailURL); len(idMatches) > 1 {
		return "https://www.amazon.co.jp/dp/" + idMatches[1]
	}
	return detailURL
}

// checkActorsInDetailPage 在详情页检查演员信息（支持多演员）
func checkActorsInDetailPage(detailURL string, actors []string) bool {
	detailDoc, err := reqx.FetchHTMLNode(detailURL, reqx.WithCookies(map[string]string{"cookie": acookie}))
	if err != nil {
		return false
	}

	// 收集所有相关信息
	authorNodes := htmlquery.Find(detailDoc, `//span[@class="author notFaded"]/a`)
	infoNodes1 := htmlquery.Find(detailDoc, `//ul[@class="a-unordered-list a-vertical a-spacing-mini"]`)
	infoNodes2 := htmlquery.Find(detailDoc, `//div[@id="detailBulletsWrapper_feature_div"]`)
	infoNodes3 := htmlquery.Find(detailDoc, `//div[@id="productDescription"]`)

	allInfo := strings.Join(collectNodeText(authorNodes), "") +
		strings.Join(collectNodeText(infoNodes1), "") +
		strings.Join(collectNodeText(infoNodes2), "") +
		strings.Join(collectNodeText(infoNodes3), "")

		// 处理名字中间可能出现的空格
	allInfo = strings.ReplaceAll(allInfo, " ", "")

	// 检查是否包含任何一个演员
	for _, actor := range actors {
		if strings.Contains(allInfo, actor) {
			return true
		}
	}
	return false
}

// collectNodeText 收集节点文本
func collectNodeText(nodes []*html.Node) []string {
	texts := make([]string, 0, len(nodes))
	for _, node := range nodes {
		texts = append(texts, htmlquery.InnerText(node))
	}
	return texts
}

// getImgSize 获取图片尺寸
func getImgSize(url string) (int, int) {
	width, height, err := reqx.FetchImgDims(url)
	if err != nil {
		return 0, 0
	}
	return width, height
}

// cleanImageURL 清理图片URL，去除尺寸限制
func cleanImageURL(url string) string {
	re := regexp.MustCompile(`\._[_]?AC_[^\.]+\.`)
	return re.ReplaceAllString(url, ".")
}

// convertHalf 转换为半角字符
func convertHalf(s string) string {
	transformer := width.Narrow
	result, _, _ := transform.String(transformer, s)
	return result
}

// contains 检查字符串是否在切片中
func contains(slice []string, str string) bool {
	return slices.Contains(slice, str)
}

// isAlnumStr 检查字符串是否为字母数字
func isAlnumStr(s string) bool {
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func handleTitle(title string) string {
	return convertHalf(titleRe.ReplaceAllString(title, ""))
}

func formatAmazonUrl(keywords string) string {
	// 格式化Amazon搜索URL
	// 这里的keywords已经是处理过的了
	if keywords == "" {
		return ""
	}
	searchQuery := url.QueryEscape(keywords)
	return "https://www.amazon.co.jp/s?k=" + searchQuery + "&ref=nb_sb_noss"
}

// 有些acotr 可能有两个名字，形式是: 名字1(名字2)，需要将其拆分成两个名字用于amazon 搜索
// 例如: "佐々木あき(佐々木明) → ["佐々木あき", "佐々木明"]
func SplitMutinameActor(actor []string) []string {
	newActors := make([]string, 0, len(actor))
	re := regexp.MustCompile(`\((.*?)\)`)
	for _, a := range actor {
		matches := re.FindStringSubmatch(a)
		if len(matches) > 1 {
			newActors = append(newActors, strings.TrimSpace(a[:re.FindStringIndex(a)[0]]), strings.TrimSpace(matches[1]))
		} else {
			newActors = append(newActors, strings.TrimSpace(a))
		}
	}
	return newActors
}
