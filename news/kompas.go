package news

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/Agmer17/nalarcrawl/internal/utils"
	"github.com/Agmer17/nalarcrawl/nalarerrors"
	"github.com/Agmer17/nalarcrawl/source"
	"github.com/PuerkitoBio/goquery"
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

	query = strings.TrimSpace(query)
	if query == "" {
		return source.Article{}, nalarerrors.ErrInvalidQuery
	}

	if c == nil {
		return source.Article{}, nalarerrors.ErrCollectorNil
	}

	sc := c.Clone()

	var (
		link              string
		scrapeErr         error
		statusErr         error
		searchPageFound   bool
		searchResultFound bool
	)

	sc.OnHTML("body", func(h *colly.HTMLElement) {
		searchPageFound = true
		searchResultFound = false

		h.DOM.Find("button.btn-main").Each(func(_ int, s *goquery.Selection) {
			if strings.ToLower(s.Text()) == "ubah kata kunci" {

				scrapeErr = nalarerrors.ErrArticleNotFound
			}

		})
	})

	sc.OnHTML("div.articleItem", func(h *colly.HTMLElement) {
		searchResultFound = true

		if link != "" {
			return
		}

		link = strings.TrimSpace(
			h.ChildAttr("a.article-link", "href"),
		)
	})

	sc.OnResponse(func(r *colly.Response) {
		if r.StatusCode >= 400 {
			statusErr = utils.HandleHttpStatusError(r.StatusCode)
		}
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
		if statusErr != nil {
			return source.Article{}, statusErr
		}

		return source.Article{}, fmt.Errorf(
			"%w: %w",
			nalarerrors.ErrRequestFailed,
			err,
		)
	}

	if statusErr != nil {
		return source.Article{}, statusErr
	}

	if scrapeErr != nil {
		return source.Article{}, scrapeErr
	}

	if !searchPageFound {
		return source.Article{}, nalarerrors.ErrSearchSelectorNotFound
	}

	if !searchResultFound {
		return source.Article{}, nalarerrors.ErrArticleNotFound
	}

	if link == "" {
		return source.Article{}, nalarerrors.ErrSearchLinkEmpty
	}

	articleURL, err := url.Parse(link)
	if err != nil {
		return source.Article{}, nalarerrors.ErrInvalidURL
	}

	// Handle relative article URLs.
	if !articleURL.IsAbs() {
		articleURL = searchQuery.ResolveReference(articleURL)
	}

	articleQuery := articleURL.Query()
	articleQuery.Set("page", "all")
	articleURL.RawQuery = articleQuery.Encode()

	return k.GetByArticleURL(ctx, articleURL.String(), c)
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
	articleURL string,
	c *colly.Collector,
) (source.Article, error) {

	if err := ctx.Err(); err != nil {
		return source.Article{}, err
	}

	if c == nil {
		return source.Article{}, nalarerrors.ErrCollectorNil
	}

	articleURL = strings.TrimSpace(articleURL)

	parsedURL, err := url.ParseRequestURI(articleURL)
	if err != nil || !parsedURL.IsAbs() ||
		(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return source.Article{}, nalarerrors.ErrInvalidURL
	}

	sc := c.Clone()

	var (
		article   source.Article
		parsed    bool
		parseErr  error
		scrapeErr error
		statusErr error
	)

	sc.OnHTML("body", func(h *colly.HTMLElement) {
		if parsed {
			return
		}

		article, parseErr = k.Parse(h)
		parsed = true
	})

	sc.OnResponse(func(r *colly.Response) {
		if r.StatusCode >= 400 {
			statusErr = utils.HandleHttpStatusError(r.StatusCode)
		}
	})

	sc.OnError(func(r *colly.Response, err error) {
		scrapeErr = err
	})

	if err := sc.Visit(articleURL); err != nil {
		if statusErr != nil {
			return source.Article{}, statusErr
		}

		return source.Article{}, fmt.Errorf(
			"%w: %w",
			nalarerrors.ErrRequestFailed,
			err,
		)
	}

	if statusErr != nil {
		return source.Article{}, statusErr
	}

	if scrapeErr != nil {
		return source.Article{}, fmt.Errorf(
			"%w: %w",
			nalarerrors.ErrRequestFailed,
			scrapeErr,
		)
	}

	if !parsed {
		return source.Article{}, nalarerrors.ErrArticleSelectorNotFound
	}

	if parseErr != nil {
		return source.Article{}, parseErr
	}

	article.URL = articleURL
	article.Source = k.Name()

	return article, nil
}

func (k *Kompas) Parse(
	h *colly.HTMLElement,
) (source.Article, error) {

	var article source.Article

	if h == nil || h.DOM == nil {
		return article, nalarerrors.ErrArticleParsingFailed
	}

	// Title
	if h.DOM.Find(".read__title").Length() == 0 {
		return article, nalarerrors.ErrArticleTitleNotFound
	}

	article.Title = strings.TrimSpace(
		h.ChildText(".read__title"),
	)

	if article.Title == "" {
		return article, nalarerrors.ErrArticleTitleNotFound
	}

	// Published date
	if h.DOM.Find("div.read__time").Length() == 0 {
		return article, nalarerrors.ErrArticleDateParseFailed
	}

	// Published date
	rawDate := h.ChildText("div.read__time")
	dateParts := strings.Split(rawDate, ",")

	if len(dateParts) < 2 {
		return article, nalarerrors.ErrArticleDateParseFailed
	}

	publishedAt, err := utils.ParseDate(
		strings.TrimSpace(dateParts[1]),
	)
	if err != nil {
		return article, fmt.Errorf(
			"%w: %w",
			nalarerrors.ErrArticleDateParseFailed,
			err,
		)
	}

	article.PublishedAt = &publishedAt

	// Article content
	if h.DOM.Find(".read__content > .clearfix").Length() == 0 {
		return article, nalarerrors.ErrArticleSelectorNotFound
	}

	var paragraphs []string

	article.QuotedPerson = make([]string, 0)

	h.ForEach(".read__content > .clearfix", func(
		_ int,
		container *colly.HTMLElement,
	) {
		container.ForEach("p", func(
			_ int,
			pe *colly.HTMLElement,
		) {
			if text := strings.TrimSpace(pe.Text); text != "" {
				paragraphs = append(paragraphs, text)
			}

			pe.ForEach("a.inner-link-tag", func(
				_ int,
				a *colly.HTMLElement,
			) {
				if name := strings.TrimSpace(a.Text); name != "" {
					article.QuotedPerson = append(
						article.QuotedPerson,
						name,
					)
				}
			})
		})
	})

	if len(paragraphs) == 0 {
		return article, nalarerrors.ErrArticleBodyNotFound
	}

	article.Body = strings.Join(paragraphs, "\n\n")
	article.Tags = []string{}

	return article, nil
}
