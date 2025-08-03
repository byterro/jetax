package main

import (
	"context"
	"fmt"
	_ "image/jpeg"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"jetax/config"
	"jetax/crawler"
	"jetax/internal/logj"
	"jetax/internal/models"
	"jetax/internal/utils"
	"jetax/reqx"
)

// 图片质量常量
const (
	MinPosterWidth = 500
	MinThumbWidth  = 200
	MinFanartWidth = 200
)

// ScraperConfig 抓取器配置
type ScraperConfig struct {
	SubtitleFolder string
	MaxConcurrent  int
	Timeout        time.Duration
}

// Scraper 电影刮削器
type Scraper struct {
	config ScraperConfig
	hub    *crawler.CrawlHub
	logger *slog.Logger
}

// NewScraper 创建新的刮削器实例
func NewScraper(config ScraperConfig, logger *slog.Logger) *Scraper {
	return &Scraper{
		config: config,
		hub:    crawler.NewCrawlHub(logger), // 使用传入的日志实例
		logger: logger,                      // 使用传入的日志实例
	}
}

// InitScraper 初始化刮削器
func InitScraper() (*Scraper, error) {
	// 初始化日志
	logj.InitLogger("scraper.log")
	loggerj := logj.GetLogj()

	// 载入配置文件
	conf, err := config.GetConfig()
	if err != nil {
		loggerj.Error("加载配置文件失败", "error", err)
		return nil, fmt.Errorf("无法加载配置文件: %w", err)
	}

	// 设置亚马逊Cookie
	if conf.Cookie.Amazon != "" {
		utils.SetAmazonCookie(conf.Cookie.Amazon)
	}

	// 设置代理
	reqx.SetDefaultClient(reqx.NewClient(reqx.WithProxy(conf.GetProxyURL())))

	// 加载ID配置
	idconf := filepath.Join(conf.File.YamlFolder, "id.yaml")
	if err := utils.LoadIDConfig(idconf); err != nil {
		loggerj.Error("加载ID配置失败", "path", idconf, "error", err)
	} else {
		loggerj.Debug("加载ID配置成功", "path", idconf)
	}

	// 加载标签配置
	genreconf := filepath.Join(conf.File.YamlFolder, "genre.yaml")
	if err := utils.InitGenreConfig(genreconf); err != nil {
		loggerj.Error("加载标签配置失败", "path", genreconf, "error", err)
	} else {
		loggerj.Debug("加载标签配置成功", "path", genreconf)
	}

	// 创建刮削器
	scraperConfig := ScraperConfig{
		SubtitleFolder: conf.File.SubtitleFolder,
		MaxConcurrent:  5,                // 配置并发数
		Timeout:        30 * time.Second, // 配置超时
	}

	return NewScraper(scraperConfig, loggerj), nil
}

// ScrapeFolder 刮削文件夹
func (s *Scraper) ScrapeFolder(ctx context.Context, folderPath string) error {
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return fmt.Errorf("读取文件夹失败: %w", err)
	}

	// 1. 分组所有 -cd* 文件
	cdPattern := regexp.MustCompile(`^(?i)([A-Za-z0-9\-]+)-cd\d+\.mp4$`)
	mainPattern := regexp.MustCompile(`^(?i)([A-Za-z0-9\-]+)\.mp4$`)
	grouped := make(map[string][]string)

	for _, entry := range entries {
		if entry.IsDir() || ctx.Err() != nil {
			continue
		}

		filename := entry.Name()
		if cdPattern.MatchString(filename) {
			mainID := cdPattern.ReplaceAllString(filename, "$1")
			grouped[mainID] = append(grouped[mainID], filename)
		} else if mainPattern.MatchString(filename) {
			mainID := mainPattern.ReplaceAllString(filename, "$1")
			grouped[mainID] = append(grouped[mainID], filename)
		}
	}

	// 2. 并发处理电影组
	var (
		wg            sync.WaitGroup
		semaphore     = make(chan struct{}, s.config.MaxConcurrent)
		errChan       = make(chan error, len(grouped))
		completedChan = make(chan struct{}, len(grouped))
		pauseControl  = &PauseController{
			pauseInterval: 20,
			pauseDuration: 25 * time.Second,
			logger:        s.logger,
		}
	)

	// 启动暂停控制器
	pauseControl.Start(ctx, completedChan)

	// 转换为切片
	var movieGroups []struct {
		id    string
		files []string
	}
	for mainID, files := range grouped {
		movieGroups = append(movieGroups, struct {
			id    string
			files []string
		}{mainID, files})
	}

	// 处理电影组
	for _, movieGroup := range movieGroups {
		if ctx.Err() != nil {
			break
		}

		// 等待暂停结束（如果处于暂停状态）
		pauseControl.WaitIfPaused(ctx)

		// 获取信号量
		select {
		case <-ctx.Done():
			return nil
		case semaphore <- struct{}{}:
		}

		wg.Add(1)
		go func(id string, movieFiles []string) {
			defer wg.Done()
			defer func() { <-semaphore }()

			// 处理单个电影
			if err := s.processMovieGroup(ctx, folderPath, id, movieFiles); err != nil {
				s.logger.Error("处理电影组失败", "mainID", id, "error", err)
				errChan <- err
			} else {
				// 任务完成，发送信号
				select {
				case completedChan <- struct{}{}:
				case <-ctx.Done():
					return
				}
			}
		}(movieGroup.id, movieGroup.files)
	}

	wg.Wait()
	close(errChan)
	close(completedChan)

	// 收集错误
	var errs []error
	for err := range errChan {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return fmt.Errorf("处理时发生 %d 个错误，第一个错误: %w", len(errs), errs[0])
	}

	s.logger.Info("🎉 所有任务处理完成", "total", len(grouped), "errors", len(errs))
	return nil
}

// PauseController 暂停控制器
type PauseController struct {
	pauseInterval int
	pauseDuration time.Duration
	logger        *slog.Logger

	mu             sync.RWMutex
	isPaused       bool
	pausedChan     chan struct{}
	completedCount int
}

// Start 启动暂停控制器
func (pc *PauseController) Start(ctx context.Context, completedChan <-chan struct{}) {
	go func() {
		for range completedChan {
			pc.mu.Lock()
			pc.completedCount++

			if pc.completedCount%pc.pauseInterval == 0 && !pc.isPaused {
				pc.logger.Info("🔄 已完成20个任务，暂停25秒...", "completed", pc.completedCount)
				pc.isPaused = true
				pc.pausedChan = make(chan struct{})
				pc.mu.Unlock()

				// 暂停指定时间
				select {
				case <-ctx.Done():
					return
				case <-time.After(pc.pauseDuration):
					pc.logger.Info("✅ 暂停结束，继续处理", "completed", pc.completedCount)

					pc.mu.Lock()
					pc.isPaused = false
					close(pc.pausedChan)
					pc.pausedChan = nil
					pc.mu.Unlock()
				}
			} else {
				pc.mu.Unlock()
			}
		}
	}()
}

// WaitIfPaused 如果处于暂停状态则等待
func (pc *PauseController) WaitIfPaused(ctx context.Context) {
	pc.mu.RLock()
	if !pc.isPaused || pc.pausedChan == nil {
		pc.mu.RUnlock()
		return
	}

	pausedChan := pc.pausedChan
	pc.mu.RUnlock()

	// 等待暂停结束
	select {
	case <-ctx.Done():
	case <-pausedChan:
	}
}

// processMovieGroup 处理电影组
func (s *Scraper) processMovieGroup(ctx context.Context, folderPath, mainID string, files []string) error {

	// 刮削电影信息
	movieInfo, err := s.hub.ScrapeMovie(mainID)
	if err != nil {
		return fmt.Errorf("刮削电影信息失败 %s: %w", mainID, err)
	}

	var actor string
	if len(movieInfo.Actress) == 0 {
		actor = "unknown"
	} else if len(movieInfo.Actress) > 1 {
		actor = "multi"
	} else {
		actor = movieInfo.Actress[0]
	}

	date := movieInfo.PublishDate

	// 创建目标目录
	var targetDir string
	if subtitlePath, err := utils.FindSubtitleFile(mainID, s.config.SubtitleFolder); subtitlePath != "" && err == nil {
		targetDir = filepath.Join(folderPath, actor, "4K", fmt.Sprintf("%s %s [4K] -C", date, mainID))
	} else {
		targetDir = filepath.Join(folderPath, actor, "4K", fmt.Sprintf("%s %s [4K]", date, mainID))
	}

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败 %s: %w", targetDir, err)
	}

	// 移动文件
	for _, fname := range files {
		srcPath := filepath.Join(folderPath, fname)
		dstPath := filepath.Join(targetDir, fname)

		if err := s.moveFile(srcPath, dstPath); err != nil {
			return fmt.Errorf("移动文件失败 %s: %w", fname, err)
		}
	}

	// 生成元数据
	if err := s.processMovieMetadata(ctx, &movieInfo, targetDir); err != nil {
		return fmt.Errorf("处理电影元数据失败: %w", err)
	}

	s.logger.Info("🟢 处理完成", "number", mainID, "targetDir", targetDir)
	return nil
}

// moveFile 移动文件
func (s *Scraper) moveFile(src, dst string) error {
	// 使用重命名方式移动文件（仅在同一分区有效）
	err := os.Rename(src, dst)
	if err != nil {
		// 如果失败（例如跨分区），则复制后删除
		if err := s.copyFile(src, dst); err != nil {
			return err
		}
		return os.Remove(src)
	}
	return nil
}

// copyFile 复制文件
func (s *Scraper) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = destFile.ReadFrom(sourceFile)
	return err
}

// processMovieMetadata 处理电影元数据
func (s *Scraper) processMovieMetadata(ctx context.Context, movie *models.MovieInfo, targetDir string) error {
	// 生成NFO文件
	if targetDir != "" {
		nfoPath := filepath.Join(targetDir, movie.DvdID+".nfo")
		if err := movie.WriteNFO(nfoPath); err != nil {
			return fmt.Errorf("生成NFO文件失败: %w", err)
		}
	}

	// 下载图片并处理
	s.downloadMovieImages(ctx, movie, targetDir)

	// 处理字幕文件
	if s.config.SubtitleFolder != "" {
		if err := s.handleSubtitles(movie.DvdID, targetDir); err != nil {
			s.logger.Error("处理字幕文件失败", "movieNumber", movie.DvdID, "error", err)
			// 继续执行，不中断流程
		}
	}

	return nil
}

// downloadMovieImages 下载电影图片
func (s *Scraper) downloadMovieImages(ctx context.Context, movie *models.MovieInfo, targetDir string) {
	if targetDir == "" {
		s.logger.Warn("目标目录未指定，无法下载电影图片", "movieNumber", movie.DvdID)
		return
	}

	// 下载封面图片
	if movie.Poster != "" && s.checkImageSize(movie.Poster, MinPosterWidth) {
		posterPath := filepath.Join(targetDir, "poster.jpg")
		if err := reqx.DownloadFile(movie.Poster, posterPath); err != nil {
			s.logger.Error("下载封面失败", "url", movie.Poster, "path", posterPath, "error", err)
		}
	}

	// 下载背景图片
	if movie.Fanart != "" && s.checkImageSize(movie.Fanart, MinFanartWidth) {
		fanartPath := filepath.Join(targetDir, "fanart.jpg")
		if err := reqx.DownloadFile(movie.Fanart, fanartPath); err != nil {
			s.logger.Error("下载背景图失败", "url", movie.Fanart, "path", fanartPath, "error", err)
		}
	}

	// 下载缩略图
	if movie.Thumb != "" && s.checkImageSize(movie.Thumb, MinThumbWidth) {
		thumbPath := filepath.Join(targetDir, "thumb.jpg")
		if err := reqx.DownloadFile(movie.Thumb, thumbPath); err != nil {
			s.logger.Error("下载缩略图失败", "url", movie.Thumb, "path", thumbPath, "error", err)
		}
	}
}

// handleSubtitles 处理字幕文件
func (s *Scraper) handleSubtitles(movieNumber, targetDir string) error {
	subtitlePath, err := utils.FindSubtitleFile(movieNumber, s.config.SubtitleFolder)
	if err != nil {
		return fmt.Errorf("查找字幕文件失败: %w", err)
	}
	if subtitlePath == "" {
		s.logger.Info("未找到字幕文件", "movieNumber", movieNumber, "subtitleFolder", s.config.SubtitleFolder)
		return nil // 如果没有找到字幕文件，直接返回
	}

	// 复制到目标目录
	if err := utils.CopySubtitleFile(subtitlePath, targetDir); err != nil {
		return fmt.Errorf("复制字幕文件到目标目录失败: %w", err)
	}

	return nil
}

// checkImageSize
func (s *Scraper) checkImageSize(imageUrl string, minWidth int) bool {
	width, _, err := reqx.FetchImgDims(imageUrl)
	if err != nil {
		s.logger.Warn("获取图片尺寸失败",
			"url", imageUrl,
			"error", err)
		return false
	}
	return width > minWidth
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: go run scrape.go <文件夹路径>")
		os.Exit(1)
	}

	// 初始化
	scraper, err := InitScraper()
	if err != nil {
		fmt.Printf("初始化失败: %v\n", err)
		os.Exit(1)
	}

	// 设置上下文，支持取消
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	// 处理文件夹
	folderPath := os.Args[1]
	if err := scraper.ScrapeFolder(ctx, folderPath); err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}
}
