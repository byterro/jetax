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

type JavdbCrawler struct{}

// Auto-register this crawler
func init() {
	Register(&CrawlerInfo{
		Name:        "javdb",
		Description: "JavDB crawler for Japanese adult videos with search capabilities",
		Factory: func() Crawler {
			return &JavdbCrawler{}
		},
	})
}

func (jc *JavdbCrawler) FetchMovieInfo(number string) (models.MovieInfo, error) {
	var movie models.MovieInfo
	movie.DvdID = number
	number = strings.ToUpper(number)

	// javdb 对某些番号需要去掉后面的后缀，如OLM-110e，start-980v等
	re := regexp.MustCompile(`^([A-Z0-9]+-\d+)`)
	if m := re.FindStringSubmatch(number); len(m) > 1 {
		number = m[1]
	}

	// Build search URL
	searchUrl := fmt.Sprintf("https://javdb.com/search?q=%s&locale=zh", number)

	// Request search page
	doc, err := reqx.FetchHTMLNode(searchUrl)
	if err != nil {
		return movie, fmt.Errorf("search page request failed: %w", err)
	}

	// Get detail page URL
	realUrl := jc.getDetailURL(doc, number)
	if realUrl == "" {
		return movie, fmt.Errorf("movie not found: %s", number)
	}

	// Ensure URL is absolute
	if !strings.HasPrefix(realUrl, "http") {
		realUrl = "https://javdb.com" + realUrl
	}

	// Request detail page
	detailDoc, err := reqx.FetchHTMLNode(realUrl)
	if err != nil {
		return movie, fmt.Errorf("detail page request failed: %w", err)
	}

	// movie.Title = strings.TrimSpace(jc.GetTitle(detailDoc))
	// movie.Actress = jc.GetActress(detailDoc)
	// movie.Producer = jc.GetStudio(detailDoc)
	// movie.Publisher = jc.GetPublisher(detailDoc)
	// movie.Duration = jc.GetRuntime(detailDoc)
	// movie.Serial = jc.GetSeries(detailDoc)
	// movie.PublishDate = jc.GetRelease(detailDoc)
	movie.Score = jc.GetScore(detailDoc)
	// movie.Plot = jc.GetPlot(detailDoc)
	// movie.Genre = jc.GetGenre(detailDoc)
	// movie.Fanart = jc.GetCover(detailDoc)
	// movie.Thumb = jc.GetThumb(detailDoc)
	// movie.ExtraFanart = jc.GetExtraFanart(detailDoc)
	// movie.Director = jc.GetDirector(detailDoc)
	return movie, nil
}

func (jc *JavdbCrawler) getDetailURL(doc *html.Node, number string) string {
	// Exact match
	boxes := htmlquery.Find(doc, `//a[@class='box']`)
	for _, box := range boxes {
		titleNode := htmlquery.FindOne(box, ".//div[@class='video-title']/strong")
		if titleNode != nil && strings.Contains(strings.ToUpper(titleNode.FirstChild.Data), number) {
			href := htmlquery.SelectAttr(box, "href")
			return href
		}
	}
	return ""
}

func (jc *JavdbCrawler) GetTitle(doc *html.Node) string {
	title := ""
	if node := htmlquery.FindOne(doc, `//h2[@class='title is-4']/span[@class="origin-title"]`); node != nil {
		title = strings.TrimSpace(htmlquery.InnerText(node))
		return title
	}
	if node := htmlquery.FindOne(doc, `//h2[@class='title is-4']/strong[@class='current-title']`); node != nil {
		title = strings.TrimSpace(htmlquery.InnerText(node))
	}
	return title
}

func (jc *JavdbCrawler) GetActress(doc *html.Node) []string {
	var actresses []string
	nodes := htmlquery.Find(doc, `//div[@class='panel-block']/strong[contains(text(), '演員:') or contains(text(), 'Actor(s):')]/../span[@class='value']/a`)
	for _, node := range nodes {
		name := strings.TrimSpace(htmlquery.InnerText(node))
		if name != "" {
			actresses = append(actresses, name)
		}
	}
	return actresses
}

func (jc *JavdbCrawler) GetStudio(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//strong[contains(text(),'片商:')]/../span/a|//strong[contains(text(),'Maker:')]/../span/a`); node != nil {
		return strings.TrimSpace(htmlquery.InnerText(node))
	}
	return ""
}

func (jc *JavdbCrawler) GetPublisher(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//strong[contains(text(),'發行:')]/../span/a|//strong[contains(text(),'Publisher:')]/../span/a`); node != nil {
		return strings.TrimSpace(htmlquery.InnerText(node))
	}
	return ""
}

func (jc *JavdbCrawler) GetRuntime(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//strong[contains(text(),'時長')]/../span|//strong[contains(text(),'Duration:')]/../span`); node != nil {
		txt := strings.TrimSpace(htmlquery.InnerText(node))
		txt = strings.ReplaceAll(txt, " 分鍾", "")
		txt = strings.ReplaceAll(txt, " minute(s)", "")
		return txt
	}
	return ""
}

func (jc *JavdbCrawler) GetSeries(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//strong[contains(text(),'系列:')]/../span/a|//strong[contains(text(),'Series:')]/../span/a`); node != nil {
		return strings.TrimSpace(htmlquery.InnerText(node))
	}
	return ""
}

func (jc *JavdbCrawler) GetRelease(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//strong[contains(text(),'日期:')]/../span|//strong[contains(text(),'Released Date:')]/../span`); node != nil {
		return strings.TrimSpace(htmlquery.InnerText(node))
	}
	return ""
}

func (jc *JavdbCrawler) GetScore(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//span[@class='score-stars']/../text()`); node != nil {
		result := strings.TrimSpace(htmlquery.InnerText(node))
		if m := regexp.MustCompile(`(\d{1}\.\d+)分`).FindStringSubmatch(result); len(m) > 1 {
			f, _ := strconv.ParseFloat(m[1], 64)
			return fmt.Sprintf("%.2f", f*2)
		}
	}
	return ""
}

func (jc *JavdbCrawler) GetPlot(doc *html.Node) string {
	// javdb 没有标准剧情简介，返回空
	return ""
}

func (jc *JavdbCrawler) GetGenre(doc *html.Node) []string {
	var genres []string
	nodes := htmlquery.Find(doc, `//strong[contains(text(),'類別:')]/../span/a|//strong[contains(text(),'Tags:')]/../span/a`)
	for _, node := range nodes {
		genre := strings.TrimSpace(htmlquery.InnerText(node))
		if genre != "" {
			genres = append(genres, genre)
		}
	}
	return genres
}

func (jc *JavdbCrawler) GetCover(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//img[@class='video-cover']`); node != nil {
		return htmlquery.SelectAttr(node, "src")
	}
	return ""
}

func (jc *JavdbCrawler) GetThumb(doc *html.Node) string {
	cover := jc.GetCover(doc)
	return strings.Replace(cover, "/covers/", "/thumbs/", 1)
}

func (jc *JavdbCrawler) GetExtraFanart(doc *html.Node) []string {
	var fanarts []string
	nodes := htmlquery.Find(doc, `//div[@class='tile-images preview-images']/a[@class='tile-item']/@href`)
	for _, node := range nodes {
		fanarts = append(fanarts, node.Data)
	}
	return fanarts
}

func (jc *JavdbCrawler) GetDirector(doc *html.Node) string {
	if node := htmlquery.FindOne(doc, `//strong[contains(text(),'導演:')]/../span/a|//strong[contains(text(),'Director:')]/../span/a`); node != nil {
		return strings.TrimSpace(htmlquery.InnerText(node))
	}
	return ""
}
