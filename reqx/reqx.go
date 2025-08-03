package reqx

import (
	"fmt"
	"image"
	_ "image/jpeg" // 支持JPEG格式
	"net/http"

	"github.com/antchfx/htmlquery"
	"github.com/imroc/req/v3"
	"golang.org/x/net/html"
)

var defaultClient *ReqxClient

type ReqxClient struct {
	client *req.Client
}

func SetDefaultClient(client *ReqxClient) {
	if client == nil {
		panic("default client cannot be nil")
	}
	defaultClient = client
}

// ClientOption 客户端配置选项
type ClientOption func(*ReqxClient)

// WithProxy 设置代理
func WithProxy(proxyURL string) ClientOption {
	return func(c *ReqxClient) {
		if proxyURL == "" {
			proxyURL = "http://127.0.0.1:7897"
		}
		c.client.SetProxyURL(proxyURL)
	}
}

// NewClient 创建新的HTTP 客户端
func NewClient(options ...ClientOption) *ReqxClient {
	c := &ReqxClient{
		client: req.C().ImpersonateChrome(),
	}

	// 应用默认选项
	WithProxy("")(c)

	// 应用自定义选项
	for _, option := range options {
		option(c)
	}

	return c
}

// RequestOption 修改为直接操作req.Request的函数类型
type RequestOption func(*req.Request)

// WithCookies 直接设置request的cookies
func WithCookies(cookies map[string]string) RequestOption {
	return func(reqst *req.Request) {
		// 检查是否有完整的cookie字符串
		if cookieStr, exists := cookies["cookie"]; exists {
			cookies, err := http.ParseCookie(cookieStr)
			if err == nil { // 忽略错误，简化代码
				reqst.SetCookies(cookies...)
			}
		} else {
			// 使用传统键值对cookie格式
			for k, v := range cookies {
				cookie := &http.Cookie{
					Name:  k,
					Value: v,
				}
				reqst.SetCookies(cookie)
			}
		}
	}
}

// WithHeaders 直接设置request的headers
func WithHeaders(headers map[string]string) RequestOption {
	return func(reqst *req.Request) {
		for k, v := range headers {
			reqst.SetHeader(k, v)
		}
	}
}

func (rc *ReqxClient) configureReq(options ...RequestOption) *req.Request {
	// 创建请求
	reqst := rc.client.R()

	// 直接应用选项到request
	for _, option := range options {
		option(reqst)
	}
	return reqst
}

func (rc *ReqxClient) DownloadFile(url string, fpath string, options ...RequestOption) error {
	reqst := rc.configureReq(options...)
	_, err := reqst.SetOutputFile(fpath).Get(url)
	if err != nil {
		return fmt.Errorf("download file error: %w", err)
	}
	return nil
}

// FetchImgDims 获取在线图片尺寸（宽度和高度）
func (rc *ReqxClient) FetchImgDims(url string, options ...RequestOption) (int, int, error) {
	reqst := rc.configureReq(options...)
	resp, err := reqst.Get(url)
	if err != nil {
		return 0, 0, fmt.Errorf("fetch image error: %w", err)
	}
	defer resp.Body.Close()
	// 解码图片获取尺寸
	config, _, err := image.DecodeConfig(resp.Body)
	if err != nil {
		return 0, 0, fmt.Errorf("decode image config error: %w", err)
	}

	return config.Width, config.Height, nil
}

// ReqxClient 的方法
func (rc *ReqxClient) FetchHTMLStr(url string, options ...RequestOption) (string, error) {
	reqst := rc.configureReq(options...)
	resp, err := reqst.Get(url)
	if err != nil {
		return "", fmt.Errorf("request error: %w", err)
	}
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}

	return resp.String(), nil
}

func (rc *ReqxClient) FetchHTMLNode(url string, options ...RequestOption) (*html.Node, error) {
	reqst := rc.configureReq(options...)
	resp, err := reqst.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP error: %d %s", resp.StatusCode, resp.Status)
	}

	// 解析HTML
	body := resp.Body
	defer body.Close()
	htmlNode, err := htmlquery.Parse(body)
	if err != nil {
		return nil, fmt.Errorf("html node parse error: %w", err)
	}

	return htmlNode, nil
}

// 包级函数
func FetchHTMLStr(url string, options ...RequestOption) (string, error) {
	return defaultClient.FetchHTMLStr(url, options...)
}

func FetchHTMLNode(url string, options ...RequestOption) (*html.Node, error) {
	return defaultClient.FetchHTMLNode(url, options...)
}

// FetchImgDims 获取在线图片尺寸（宽度和高度）
func FetchImgDims(url string) (int, int, error) {
	return defaultClient.FetchImgDims(url)
}

func DownloadFile(url string, fpath string, options ...RequestOption) error {
	return defaultClient.DownloadFile(url, fpath, options...)
}
