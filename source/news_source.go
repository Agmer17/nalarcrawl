package source

import (
	"context"

	"github.com/gocolly/colly/v2"
)

type NewsSource interface {
	Name() string
	Domain() string
	Host() string

	GetOneByTopic(ctx context.Context, query string, c *colly.Collector) (Article, error)

	GetAllByTopic(ctx context.Context, query string, page int, c *colly.Collector) ([]Article, error)

	GetByArticleURL(ctx context.Context, url string, c *colly.Collector) (Article, error)

	Parse(html *colly.HTMLElement) (Article, error)
}
