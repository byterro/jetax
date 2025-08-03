package crawler

import (
	"fmt"
	"jetax/internal/models"
	"jetax/reqx"
	"regexp"
	"strconv"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

type MgstageCrawler struct{}

// Auto-register this crawler
func init() {
	Register(&CrawlerInfo{
		Name:        "mgstage",
		Description: "MGStage crawler for amateur and professional videos",
		Factory: func() Crawler {
			return &MgstageCrawler{}
		},
	})
}

// FetchMovieInfo 获取影片信息
func (mc *MgstageCrawler) FetchMovieInfo(number string) (models.MovieInfo, error) {
	var movie models.MovieInfo
	movie.DvdID = number
	number = strings.ToUpper(number)

	// 构建请求URL
	url := fmt.Sprintf("https://www.mgstage.com/product/product_detail/%s/", number)

	// 使用reqx包发送请求并解析HTML
	doc, err := reqx.FetchHTMLNode(url, reqx.WithCookies(map[string]string{"adc": "1"}))
	if err != nil {
		return movie, err
	}

	// 提取信息
	movie.Title = mc.GetTitle(doc)
	movie.Actress = mc.GetActress(doc)
	movie.Duration = mc.GetRuntime(doc)
	movie.Producer = mc.GetStudio(doc)
	movie.Publisher = mc.GetPublisher(doc)
	movie.Series = mc.GetSeries(doc)
	movie.PublishDate = mc.GetRelease(doc)
	movie.Score = mc.GetScore(doc)
	movie.Plot = mc.GetOutline(doc)
	movie.Genre = mc.GetGenre(doc)
	movie.Thumb = mc.GetThumb(doc)
	movie.Poster = mc.GetPoster(movie.Thumb)
	movie.ExtraFanart = mc.GetExtraFanart(doc)

	return movie, nil
}

// GetTitle 获取标题
func (mc *MgstageCrawler) GetTitle(doc *html.Node) string {
	title := htmlquery.FindOne(doc, `//*[@id="center_column"]/div[1]/h1/text()`)
	if title == nil {
		return ""
	}
	return strings.TrimSpace(strings.Replace(title.Data, "/", ",", -1))
}

// GetActress 获取演员
func (mc *MgstageCrawler) GetActress(doc *html.Node) []string {
	var actresses []string

	// 先尝试获取链接中的演员名
	nodes := htmlquery.Find(doc, `//th[contains(text(),"出演")]/../td/a/text()`)
	if len(nodes) == 0 {
		// 如果没有链接,则获取纯文本的演员名
		nodes = htmlquery.Find(doc, `//th[contains(text(),"出演")]/../td/text()`)
	}

	for _, node := range nodes {
		name := strings.TrimSpace(node.Data)
		if name != "" {
			actresses = append(actresses, name)
		}
	}

	return actresses
}

// GetRuntime 获取时长
func (mc *MgstageCrawler) GetRuntime(doc *html.Node) string {
	runtime := ""
	nodes := htmlquery.Find(doc, `//th[contains(text(),"収録時間：")]/../td/text()`)
	if len(nodes) > 0 {
		runtime = strings.TrimSpace(strings.Replace(nodes[0].Data, "min", "", -1))
	}
	return runtime
}

// GetStudio 获取制作商
func (mc *MgstageCrawler) GetStudio(doc *html.Node) string {
	studio := ""
	nodes := htmlquery.Find(doc, `//th[contains(text(),"メーカー：")]/../td/a/text()`)
	if len(nodes) > 0 {
		studio = strings.TrimSpace(nodes[0].Data)
	}
	return studio
}

// GetPublisher 获取发行商
func (mc *MgstageCrawler) GetPublisher(doc *html.Node) string {
	publisher := ""
	nodes := htmlquery.Find(doc, `//th[contains(text(),"レーベル：")]/../td/a/text()`)
	if len(nodes) > 0 {
		publisher = strings.TrimSpace(nodes[0].Data)
	}
	return publisher
}

// GetSeries 获取系列
func (mc *MgstageCrawler) GetSeries(doc *html.Node) string {
	series := ""
	nodes := htmlquery.Find(doc, `//th[contains(text(),"シリーズ：")]/../td/a/text()`)
	if len(nodes) > 0 {
		series = strings.TrimSpace(nodes[0].Data)
	}
	return series
}

// GetRelease 获取发行日期
func (mc *MgstageCrawler) GetRelease(doc *html.Node) string {
	// 优先使用商品発売日，如果没有则使用配信開始日
	xpath := []string{
		`//th[contains(text(),"商品発売日：")]/../td`,
		`//th[contains(text(),"配信開始日：")]/../td`,
	}
	for _, xp := range xpath {
		if node := htmlquery.FindOne(doc, xp); node != nil {
			return strings.TrimSpace(strings.ReplaceAll(htmlquery.InnerText(node), "/", "-"))
		}
	}
	return ""
}

// GetScore 获取评分
func (mc *MgstageCrawler) GetScore(doc *html.Node) string {
	score := ""
	nodes := htmlquery.Find(doc, `//td[@class="review"]/span/@class`)
	if len(nodes) > 0 {
		if matches := regexp.MustCompile(`star_(\d+)`).FindStringSubmatch(nodes[0].Data); len(matches) > 1 {
			score = fmt.Sprintf("%.1f", float64(atoi(matches[1]))/10.0)
		}
	}
	return score
}

// GetOutline 获取剧情简介
func (mc *MgstageCrawler) GetOutline(doc *html.Node) string {
	var outline string
	node := htmlquery.FindOne(doc, `//p[@class="txt introduction"]`)
	if node != nil {
		outline = strings.TrimSpace(htmlquery.InnerText(node))
	}
	if outline == "" {
		node = htmlquery.FindOne(doc, `//p[@class="txt introduction"]/following-sibling::p[1]`)
		if node != nil {
			outline = strings.TrimSpace(htmlquery.InnerText(node))
		}
	}

	return outline
}

// GetGenre 获取影片标签
func (mc *MgstageCrawler) GetGenre(doc *html.Node) []string {
	var genres []string
	nodes := htmlquery.Find(doc, `//th[contains(text(),"ジャンル：")]/../td/a/text()`)
	for _, node := range nodes {
		genre := strings.TrimSpace(node.Data)
		if genre != "" {
			genres = append(genres, genre)
		}
	}
	return genres
}

// GetCover 获取封面图片URL
func (mc *MgstageCrawler) GetThumb(doc *html.Node) string {
	thumb := ""
	nodes := htmlquery.Find(doc, `//a[@id="EnlargeImage"]/@href`)
	if len(nodes) > 0 {
		thumb = htmlquery.InnerText(nodes[0])
	}
	return thumb
}

// GetPoster 获取缩略图URL
func (mc *MgstageCrawler) GetPoster(thumbUrl string) string {
	if thumbUrl == "" {
		return ""
	}
	return strings.Replace(thumbUrl, "/pb_", "/pf_", 1)
}

// GetExtraFanart 获取预览图
func (mc *MgstageCrawler) GetExtraFanart(doc *html.Node) []string {
	var fanarts []string
	nodes := htmlquery.Find(doc, `//dl[@id='sample-photo']/dd/ul/li/a[@class='sample_image']/@href`)
	for _, node := range nodes {
		fanarts = append(fanarts, htmlquery.InnerText(node))
	}
	return fanarts
}

func atoi(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
