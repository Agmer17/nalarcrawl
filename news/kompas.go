package news

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Agmer17/nalarcrawl/internal/utils"
	"github.com/Agmer17/nalarcrawl/source"
	"github.com/gocolly/colly/v2"
)

type Kompas struct{}

func NewKompas() *Kompas {
	return &Kompas{}
}

func (k *Kompas) Name() string {
	return "Kompas"
}

func (k *Kompas) Domain() string {
	return "kompas.com"
}

func (k *Kompas) Host() string {
	return "www.kompas.com"
}

func (k *Kompas) GetOneByTopic(
	ctx context.Context,
	query string,
	c *colly.Collector,
) (source.Article, error) {

	if err := ctx.Err(); err != nil {
		return source.Article{}, err
	}

	sc := c.Clone()

	var link string
	var scrapeErr error

	sc.OnHTML("div.articleItem", func(h *colly.HTMLElement) {
		if link != "" {
			return
		}
		link = h.ChildAttr("a.article-link", "href")
	})

	sc.OnError(func(r *colly.Response, err error) {
		scrapeErr = err
	})

	q := url.Values{}
	q.Set("q", query)
	q.Set("type", "article")
	searchQuery := &url.URL{
		Scheme:   "https",
		Host:     "search.kompas.com",
		Path:     "/search",
		RawQuery: q.Encode(),
	}

	if err := sc.Visit(searchQuery.String()); err != nil {
		return source.Article{}, err
	}
	if scrapeErr != nil {
		return source.Article{}, scrapeErr
	}
	if link == "" {
		return source.Article{}, errors.New("kompas: artikel tidak ditemukan untuk query: " + query)
	}

	return k.GetByArticleURL(ctx, link+"?page=all", c)
}

func (k *Kompas) GetAllByTopic(
	ctx context.Context,
	query string,
	page int,
	c *colly.Collector,
) ([]source.Article, error) {
	return nil, nil
}

func (k *Kompas) GetByArticleURL(
	ctx context.Context,
	url string,
	c *colly.Collector,
) (source.Article, error) {

	if err := ctx.Err(); err != nil {
		return source.Article{}, err
	}

	sc := c.Clone()

	var scrapeErr error
	var article source.Article
	parsed := false

	sc.OnHTML("body", func(h *colly.HTMLElement) {
		if parsed {
			return
		}
		article = k.Parse(h)
		parsed = true
	})

	sc.OnError(func(r *colly.Response, e error) {
		scrapeErr = e
	})

	if err := sc.Visit(url); err != nil {
		return source.Article{}, err
	}
	if scrapeErr != nil {
		return source.Article{}, scrapeErr
	}
	if !parsed {
		return source.Article{}, errors.New("kompas: selector artikel tidak cocok, struktur HTML mungkin berubah: " + url)
	}

	article.URL = url
	article.Source = k.Name()

	return article, nil
}

func (k *Kompas) Parse(h *colly.HTMLElement) source.Article {
	var article source.Article

	// judul
	article.Title = strings.TrimSpace(h.ChildText(".read__title"))

	//tanggal berita
	var date time.Time
	rawDt := h.ChildText("div.read__time")
	dtParts := strings.Split(rawDt, ",")
	if len(dtParts) >= 2 {
		upDate, _ := utils.ParseDate(strings.TrimSpace(dtParts[1]))
		date = upDate
	}
	article.PublishedAt = &date
	//----

	var paragraphs []string
	article.QuotedPerson = make([]string, 0)

	h.ForEachWithBreak(".read__content > .clearfix", func(_ int, container *colly.HTMLElement) bool {
		fmt.Println("")
		container.ForEach("p", func(_ int, pe *colly.HTMLElement) {
			if text := strings.TrimSpace(pe.Text); text != "" {
				paragraphs = append(paragraphs, text)
			}

			pe.ForEach("a.inner-link-tag", func(_ int, a *colly.HTMLElement) {
				if name := strings.TrimSpace(a.Text); name != "" {
					article.QuotedPerson = append(article.QuotedPerson, name)
				}
			})
		})

		return false
	})

	article.Body = strings.Join(paragraphs, "\n\n")

	article.Tags = []string{}

	return article
}
