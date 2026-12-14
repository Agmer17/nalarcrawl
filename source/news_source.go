package source

import (
	"context"

	"github.com/gocolly/colly/v2"
)

type NewsSource interface {
	Name() string
	Domain() string
	Host() string

	GetOneByTopic(ctx context.Context, c *colly.Collector, query string) (Article, error)

	GetAllByTopic(ctx context.Context, c *colly.Collector, query string, page int) ([]Article, error)

	GetByArticleURL(ctx context.Context, c *colly.Collector, url string) (Article, error)

	Parse(html *colly.HTMLElement) (Article, error)
}
