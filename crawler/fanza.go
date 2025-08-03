package crawler

import (
	"fmt"
	"strconv"
	"strings"

	"jetax/internal/models"
	"jetax/internal/utils"
	"jetax/reqx"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

// Auto-register this crawler
func init() {
	Register(&CrawlerInfo{
		Name:        "fanza",
		Description: "Fanza (DMM) crawler for Japanese adult videos in videoa page",
		Factory: func() Crawler {
			return NewFanzaCrawler(nil) // 使用默认的ID解析函数
		},
	})
}

// 解析plot 如果遇见这个，可以跳过后面的促销信息
var shouldRm = "-------"

// videoa
const digitalVideoa string = "https://www.dmm.co.jp/digital/videoa/-/detail/=/cid="

// dvd
// const monoDvd string = "https://www.dmm.co.jp/mono/dvd/-/detail/=/cid="

// const digpic string = "https://pics.dmm.co.jp/digital/video"
const digpicHD string = "https://awsimgsrc.dmm.co.jp/pics_dig/digital/video"
const dvdpic string = "https://pics.dmm.co.jp/mono/movie/adult"

type ResolveCidsFunc = func(id string) (cid, dcid string, err error)

// 步骤3：修改FanzaCrawler结构体
type FanzaCrawler struct {
	resolveCIDs ResolveCidsFunc
}

// 步骤4：添加构造函数
func NewFanzaCrawler(resolveFunc ResolveCidsFunc) *FanzaCrawler {
	if resolveFunc == nil {
		resolveFunc = utils.ResolveQueryIDs
	}
	return &FanzaCrawler{resolveCIDs: resolveFunc}
}

func (fc *FanzaCrawler) FetchMovieInfo(id string) (models.MovieInfo, error) {
	var movie models.MovieInfo

	cid, dcid, err := fc.resolveCIDs(id)
	if err != nil {
		return movie, fmt.Errorf("无法解析ID %s: %w", id, err)
	}

	videoUrl := digitalVideoa + cid
	doc, err := reqx.FetchHTMLNode(videoUrl, reqx.WithCookies(map[string]string{"age_check_done": "1"}))
	if err != nil {
		return movie, err
	}
	movie.Title = fc.GetTitle(doc)
	movie.Actress = fc.GetActress(doc)
	movie.PublishDate = fc.GetRelease(doc)
	movie.Duration = fc.GetRuntime(doc)
	movie.Director = fc.GetDirector(doc)
	movie.Series = fc.GetSeries(doc)
	movie.Producer = fc.GetStudio(doc)
	movie.Publisher = fc.GetPublisher(doc)
	movie.Genre = fc.GetGenre(doc)
	movie.Plot = fc.GetPlot(doc)
	movie.ExtraFanart = fc.GetExtrafanart(doc)

	movie.Thumb = fc.GetDvdCover(dcid)
	movie.Fanart = fc.GetVideoaCover(cid)
	movie.Poster = fc.GetVideoaPoster(cid)
	return movie, nil
}

// GetTitle 从 HTML 节点提取标题
func (fc *FanzaCrawler) GetTitle(doc *html.Node) string {
	// 尝试不同的 XPath 路径
	if node := htmlquery.FindOne(doc, `//h1[@id="title"]`); node != nil {
		return strings.TrimSpace(htmlquery.InnerText(node))
	}
	return ""
}

func (fc *FanzaCrawler) GetActress(doc *html.Node) []string {
	if nodes := htmlquery.Find(doc, "//span[@id='performer']/a"); len(nodes) > 0 {
		return innnerTexts(nodes)
	}
	return nil
}

func (f *FanzaCrawler) GetStudio(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, "//td[contains(text(),'メーカー')]/following-sibling::td/a"); node != nil {
		return htmlquery.InnerText(node)
	}
	return ""
}

// 获取发行商
func (f *FanzaCrawler) GetPublisher(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, "//td[contains(text(),'レーベル')]/following-sibling::td/a"); node != nil {
		return htmlquery.InnerText(node)
	}
	return ""
}

func (f *FanzaCrawler) GetRuntime(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, "//td[contains(text(),'収録時間')]/following-sibling::td"); node != nil {
		return extractDigits(htmlquery.InnerText(node))
	}
	return ""
}

func (f *FanzaCrawler) GetSeries(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, "//td[contains(text(),'シリーズ')]/following-sibling::td/a"); node != nil {
		return htmlquery.InnerText(node)
	}
	return ""
}

func (f *FanzaCrawler) GetRelease(doc *html.Node) string {
	xpaths := []string{
		"//td[contains(text(),'発売日')]/following-sibling::td",
		"//th[contains(text(),'発売日')]/following-sibling::td",
		"//td[contains(text(),'配信開始日')]/following-sibling::td",
		"//th[contains(text(),'配信開始日')]/following-sibling::td",
	}
	for _, xp := range xpaths {
		if node := htmlquery.FindOne(doc, xp); node != nil {
			return normalizeDate(htmlquery.InnerText(node))
		}
	}
	return ""
}

func (f *FanzaCrawler) GetGenre(doc *html.Node) []string {
	if nodes := htmlquery.Find(doc, "//td[contains(text(),'ジャンル')]/following-sibling::td/a"); len(nodes) > 0 {
		return innnerTexts(nodes)
	}
	return nil
}

func (f *FanzaCrawler) GetDirector(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, "//td[contains(text(),'監督')]/following-sibling::td/a"); node != nil {
		return htmlquery.InnerText(node)
	}
	return ""
}

func (f *FanzaCrawler) GetPlot(doc *html.Node) string {
	nodes := htmlquery.Find(doc, "//table[@class='mg-b12']//div[@class='mg-b20 lh4']/text()")

	if len(nodes) == 0 {
		return "" // 如果没有找到任何文本节点，返回空字符串
	}
	// 将所有文本节点的内容合并
	var plotParts []string
	for _, node := range nodes {
		text := strings.TrimSpace(node.Data)
		if strings.Contains(text, shouldRm) {
			// 如果遇到 shouldRm，跳过后面的促销信息
			break
		}
		if text != "" {
			plotParts = append(plotParts, text)
		}
	}

	plot := strings.Join(plotParts, "\n")

	// 清理和格式化文本
	plot = strings.TrimSpace(plot)
	plot = strings.ReplaceAll(plot, "「コンビニ受取」対象商品です。詳しくはこちらをご覧ください。", "")

	return strings.TrimSpace(plot)
}

func (f *FanzaCrawler) GetExtrafanart(doc *html.Node) []string {
	// 先尝试第一个 xpath
	resultList := htmlquery.Find(doc, "//div[@id='sample-image-block']/a")
	if len(resultList) == 0 {
		// 再尝试第二个 xpath
		resultList = htmlquery.Find(doc, "//a[@name='sample-image']/img")
	}

	var result []string
	for i, node := range resultList {
		var url string
		// 第一种情况：<a href="...">
		if href := htmlquery.SelectAttr(node, "href"); href != "" {
			url = href
		}
		// 第二种情况：<img data-lazy="...">
		if dataLazy := htmlquery.SelectAttr(node, "data-lazy"); dataLazy != "" {
			url = dataLazy
		}
		// 替换 -{i+1}.jpg 为 jp-{i+1}.jpg
		old := "-" + strconv.Itoa(i+1) + ".jpg"
		new := "jp-" + strconv.Itoa(i+1) + ".jpg"
		url = strings.Replace(url, old, new, 1)
		result = append(result, url)
	}
	return result
}

func normalizeDate(s string) string {
	s = strings.ReplaceAll(s, "/", "-")
	// 只保留第一个 yyyy-mm-dd
	for _, part := range strings.Fields(s) {
		if len(part) >= 8 && strings.Count(part, "-") == 2 {
			return part
		}
	}
	return s
}

func extractDigits(s string) string {
	var digits []rune
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		}
	}
	return string(digits)
}

func (f *FanzaCrawler) GetVideoaPoster(cid string) string {
	return fmt.Sprintf("%s/%s/%sps.jpg", digpicHD, cid, cid)
}

func (f *FanzaCrawler) GetVideoaCover(cid string) string {
	return fmt.Sprintf("%s/%s/%spl.jpg", digpicHD, cid, cid)
}

func (f *FanzaCrawler) GetDvdCover(dcid string) string {
	return fmt.Sprintf("%s/%s/%spl.jpg", dvdpic, dcid, dcid)
}
