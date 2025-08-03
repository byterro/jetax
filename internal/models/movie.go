package models

import (
	"strings"

	"github.com/beevik/etree"
)

type MovieInfo struct {
	DvdID       string
	Title       string // normal title, should be in Japanese
	TitleZh     string // the title in Chinese
	Series      string
	Plot        string
	PlotZh      string // 剧情简介的中文翻译
	Genre       []string
	Score       string
	Actress     []string // always care about the actress, no actor in JAV
	Director    string
	Duration    string
	Producer    string
	Publisher   string
	PublishDate string // 使用发售日而不是配信日

	// the pic below should be downloaded in the last step
	// Poster may be absent, now we don't support to cut thumb from poster
	// Thumb is the thumbnail image, usually a pic with size 800x538.
	// Fanart is the background image, usually a larger version of Thumb,may be the same as thumb
	// ExtraFanart is a list of additional fanart images, can be multiple
	Poster      string
	Thumb       string
	Fanart      string
	ExtraFanart []string
}

// 在刮削后必须存在的字段列表，如果不存在，应该请求用户手动输入。
var scrapeFields = []string{
	"dvdid",       // DVD ID
	"title",       // 标题
	"plot",        // 剧情简介
	"genre",       // 类型
	"score",       // 评分
	"actress",     // 演员列表
	"thumb",       // 缩略图
	"poster",      // 海报
	"fanart",      // 背景图
	"publishdate", // 发售日期
	"duration",    // 片长
	"director",    // 导演
	"producer",    // 制片人
	"publisher",   // 出版商
	// "extrafanart", // 额外的粉丝艺术图
}

// 预计算的字段映射表，避免每次都进行字符串比较
var FieldCheckMap = map[string]func(*MovieInfo) bool{
	"title":   func(m *MovieInfo) bool { return m.Title != "" },
	"titlezh": func(m *MovieInfo) bool { return m.TitleZh != "" },
	"serial":  func(m *MovieInfo) bool { return m.Series != "" },
	"plot":    func(m *MovieInfo) bool { return m.Plot != "" },
	"plotzh":  func(m *MovieInfo) bool { return m.PlotZh != "" },
	"genre":   func(m *MovieInfo) bool { return len(m.Genre) > 0 },
	"score":   func(m *MovieInfo) bool { return m.Score != "" },
	"actress": func(m *MovieInfo) bool { return len(m.Actress) > 0 },
	"thumb":   func(m *MovieInfo) bool { return m.Thumb != "" },
	"poster":  func(m *MovieInfo) bool { return m.Poster != "" },
	// "extrafanart": func(m *MovieInfo) bool { return len(m.ExtraFanart) > 0 },
	"fanart":      func(m *MovieInfo) bool { return m.Fanart != "" },
	"publishdate": func(m *MovieInfo) bool { return m.PublishDate != "" },
	"duration":    func(m *MovieInfo) bool { return m.Duration != "" },
	"director":    func(m *MovieInfo) bool { return m.Director != "" },
	"producer":    func(m *MovieInfo) bool { return m.Producer != "" },
	"publisher":   func(m *MovieInfo) bool { return m.Publisher != "" },
	"dvdid":       func(m *MovieInfo) bool { return m.DvdID != "" },
}

// IsFieldFilled 检查指定字段是否已填充（高性能版本）
func (m *MovieInfo) IsFieldFilled(field string) bool {
	if m == nil {
		return false
	}

	// 直接从map查找，避免字符串转换和switch语句
	if checkFunc, exists := FieldCheckMap[strings.ToLower(field)]; exists {
		return checkFunc(m)
	}

	return false
}

// GetUnfilledFields 返回所有未填充的字段名称列表
func (m *MovieInfo) GetUnfilledFields() []string {
	if m == nil {
		return scrapeFields
	}

	var unfilledFields []string

	// 只遍历scrapeFields中的字段
	for _, field := range scrapeFields {
		// 使用FieldCheckMap中的检查函数
		if checkFunc, exists := FieldCheckMap[field]; exists {
			if !checkFunc(m) {
				unfilledFields = append(unfilledFields, field)
			}
		}
	}

	return unfilledFields
}

func (m *MovieInfo) IsAllFieldsFilled() bool {
	if m == nil {
		return false
	}

	// 检查所有指定字段是否都已填充
	for _, field := range scrapeFields {
		if !m.IsFieldFilled(field) {
			return false
		}
	}
	return true
}

// WriteNFO writes the MovieInfo to an NFO file compatible with Kodi/Jellyfin
// NFO spec: https://kodi.wiki/view/NFO_files/Movies
func (m *MovieInfo) WriteNFO(nfoFile string) error {
	// Create root movie element
	doc := etree.NewDocument()
	doc.CreateProcInst("xml", `version="1.0" encoding="UTF-8" standalone="yes"`)

	movie := doc.CreateElement("movie")

	// 使用ZH 标题作为原始标题
	movie.CreateElement("title").SetText(m.Title)
	// movie.CreateElement("originaltitle").SetText(m.Title)

	// Rating/Score
	if m.Score != "" {
		movie.CreateElement("rating").SetText(m.Score)
	}

	// 使用翻译之后的剧情简介作为主要简介
	// movie.CreateElement("originalplot").SetText(m.Plot)
	movie.CreateElement("plot").SetText(m.Plot)

	if m.Plot != "" {

	}

	// Runtime/Duration
	if m.Duration != "" {
		movie.CreateElement("runtime").SetText(m.Duration)
	}

	// MPAA Rating - hardcoded to NC-17 for adult content
	movie.CreateElement("mpaa").SetText("NC-17")

	// Unique IDs - DVD ID and CID
	if m.DvdID != "" {
		uniqueId := movie.CreateElement("uniqueid")
		uniqueId.SetText(m.DvdID)
		uniqueId.CreateAttr("type", "num")
		uniqueId.CreateAttr("default", "true")
	}

	for _, genre := range m.Genre {
		if genre != "" {
			movie.CreateElement("genre").SetText(genre)
		}
	}

	// Country
	movie.CreateElement("country").SetText("JP")

	// Series information
	if m.Series != "" {
		set := movie.CreateElement("set")
		set.CreateElement("name").SetText(m.Series)
	}

	// Director
	if m.Director != "" {
		movie.CreateElement("director").SetText(m.Director)
	}

	// Premiere/Release date
	if m.PublishDate != "" {
		movie.CreateElement("premiered").SetText(m.PublishDate)
	}

	// Studio/Producer
	if m.Producer != "" {
		movie.CreateElement("studio").SetText(m.Producer)
	}

	// Actresses with optional photos
	for _, actress := range m.Actress {
		if actress != "" {
			actor := movie.CreateElement("actor")
			actor.CreateElement("name").SetText(actress)
		}
	}

	// Write to file
	doc.Indent(2)
	return doc.WriteToFile(nfoFile)
}
