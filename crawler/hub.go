package crawler

import (
	"jetax/internal/models"
	"jetax/internal/utils"
	"jetax/reqx"
	"log/slog"
	"regexp"
	"strings"
)

var HDpicWidth = 800 // HD图片的最小宽度

// CrawlHub coordinates the scraping process across multiple websites
type CrawlHub struct {
	Logger   *slog.Logger
	Crawlers map[string]Crawler
}

// NewCrawlHub creates a new crawler orchestrator with the given configuration
func NewCrawlHub(logger *slog.Logger) *CrawlHub {
	if logger == nil {
		logger = slog.Default()
	}
	globalRegistry.SetLogger(logger)
	crawlers := GetAllCrawlers()
	logger.Debug("Initialized crawler orchestrator",
		"numCrawlers", len(crawlers),
		"crawlers", GetCrawlerNames())
	return &CrawlHub{
		Logger:   logger,
		Crawlers: crawlers,
	}
}

// ScrapeMovie orchestrates scraping movie data from multiple sources according to configuration
func (o *CrawlHub) ScrapeMovie(number string) (models.MovieInfo, error) {
	o.Logger.Info("Starting movie scrape", "number", number)
	mainCrawler, exists := o.Crawlers["fanza"]
	if !exists {
		o.Logger.Error("🔴 Fanza crawler not implemented, cannot scrape movie")
	}
	movie, err := mainCrawler.FetchMovieInfo(number)
	movie.DvdID = number // 确保 DvdID 始终是原始的 number
	if err != nil {
		o.Logger.Error("🔴 Failed to fetch movie info", "error", err)
		return movie, err
	}

	// 使用javdb 获取 评分
	scoreCrawler, exists := o.Crawlers["javdb"]
	if !exists {
		o.Logger.Error("🔴 JavDB crawler not implemented, skipping score fetch")
	} else {
		scoreMovie, err := scoreCrawler.FetchMovieInfo(number)
		if err != nil {
			o.Logger.Warn("Failed to fetch score from JavDB", "error", err)
		} else if scoreMovie.Score != "" {
			movie.Score = scoreMovie.Score
			o.Logger.Debug("Fetched score from JavDB", "score", movie.Score)
		}
	}

	movie.Title = handleWithTitle(movie.Title, movie.Actress)
	// movie.Plot = handleWithPlot(movie.Plot)
	// unfilled := movie.GetUnfilledFields()

	// 使用 amazon 获取封面 poster
	w, _, err := reqx.FetchImgDims(movie.Poster)
	if err != nil {
		o.Logger.Warn("Failed to fetch image dimensions", "error", err)
	}
	if w < 800 {
		poster := utils.GetBigPicByAmazon(movie.Title, movie.Actress)
		if poster != "" {
			movie.Poster = poster
			o.Logger.Info("Fetched poster from Amazon", "poster", movie.Poster, "id", movie.DvdID)
		} else {
			o.Logger.Error("🔴 Failed to fetch poster from Amazon", "movie", movie.DvdID, "title", movie.Title)
		}
	}

	// 检查fanart 是否存在，如果不存在，则直接复制thumb
	if movie.Fanart == "" {
		if movie.Thumb != "" {
			movie.Fanart = movie.Thumb
			o.Logger.Debug("Fanart not found, using Thumb as Fanart", "fanart", movie.Fanart)
		} else {
			o.Logger.Warn("🔴 No Fanart or Thumb available")
		}
	}

	// 开始处理标题和简介 的翻译
	o.TranslateMovieInfo(&movie)

	unfilled := movie.GetUnfilledFields()
	if len(unfilled) > 0 {
		o.Logger.Warn("🟡 unfilled field is", "unfilled", unfilled)
	}

	return movie, nil
}

func (o *CrawlHub) TranslateMovieInfo(movie *models.MovieInfo) error {
	// 开始处理标题和简介 的翻译
	// ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	// titleZh, err := utils.Translate.Translate(ctx, movie.Title)
	// if err != nil || titleZh == "" {
	// 	movie.TitleZh = movie.Title // 如果翻译失败，则使用原始标题
	// 	o.Logger.Warn("🟡 Failed to translate title", "error", err)
	// } else {
	// 	movie.TitleZh = titleZh
	// 	o.Logger.Debug("Translated title", "titleZh", movie.TitleZh)
	// }
	// plotZh, err := utils.Translate.Translate(ctx, movie.Plot)
	// if err != nil || plotZh == "" {
	// 	movie.PlotZh = movie.Plot // 如果翻译失败，则使用原始简介
	// 	o.Logger.Warn("🟡 Failed to translate plot", "error", err)
	// } else {
	// 	movie.PlotZh = plotZh
	// 	o.Logger.Debug("Translated plot", "plotZh", movie.PlotZh)
	// }
	// cancel()

	// 开始映射所有标签
	movie.Genre = utils.TranslateGenre(movie.Genre)

	// 映射所有的演员,现在暂时不映射
	// movie.Actress = utils.TranslateActor(movie.Actress)

	return nil
}

// 注意，如果有多个演员的话，那么确保演员列表的出现顺序和标题后面出现的一样
func handleWithTitle(title string, actors []string) string {
	re := regexp.MustCompile(`【.*】`)
	titleNew := re.ReplaceAllString(title, "")
	titleNew = strings.TrimSpace(titleNew)
	actorstr := strings.Join(actors, " ")
	return strings.TrimSpace(strings.TrimSuffix(titleNew, actorstr))
}

func handleWithPlot(plot string) string {
	re := regexp.MustCompile(`【.*】`)
	plotNew := re.ReplaceAllString(plot, "")
	plotNew = strings.TrimSpace(plotNew)
	return plotNew
}
