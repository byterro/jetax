package crawler

import (
	"jetax/internal/models"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

type Crawler interface {
	// id 这里应该是 ABC-123这种格式
	FetchMovieInfo(id string) (models.MovieInfo, error)
}

func innnerTexts(nodes []*html.Node) []string {
	var arr []string
	for _, n := range nodes {
		arr = append(arr, strings.TrimSpace(htmlquery.InnerText(n)))
	}
	return arr
}
