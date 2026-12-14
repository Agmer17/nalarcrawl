package news

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Agmer17/nalarcrawl/internal/utils"
	"github.com/Agmer17/nalarcrawl/nalarerrors"
	"github.com/Agmer17/nalarcrawl/source"
	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"golang.org/x/sync/errgroup"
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
	c *colly.Collector,
	query string,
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

	sc.OnError(func(r *colly.Response, err error) {
		statusErr = utils.HandleHttpStatusError(r.StatusCode)
	})

	if err := sc.Visit(buildSearchUrl(query, 1)); err != nil {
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

	articleQuery := articleURL.Query()
	articleQuery.Set("page", "all")
	articleURL.RawQuery = articleQuery.Encode()

	return k.GetByArticleURL(ctx, c, articleURL.String())
}

func (k *Kompas) GetAllByTopic(
	ctx context.Context,
	c *colly.Collector,
	query string,
	page int,
) ([]source.Article, error) {

	res, err := k.fetchKompasResult(ctx, c, query, page)
	if err != nil {
		return nil, err
	}

	var urls []string
	for _, v := range res {
		urls = append(urls, v.Links...)
	}

	articles := make([]source.Article, len(urls))

	g, artCtx := errgroup.WithContext(ctx)
	g.SetLimit(5) // lebih dari ini kena rate limit

	for i, u := range urls {
		g.Go(func() error {
			if err := artCtx.Err(); err != nil {
				return err
			}

			ar, err := k.GetByArticleURL(artCtx, c, u)
			if err != nil {
				return err
			}

			articles[i] = ar
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return articles, nil
}
func (k *Kompas) GetByArticleURL(
	ctx context.Context,
	c *colly.Collector,
	articleURL string,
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
		statusErr error
	)

	sc.OnHTML("body", func(h *colly.HTMLElement) {
		if parsed {
			return
		}

		article, parseErr = k.Parse(h)
		parsed = true
	})

	sc.OnError(func(r *colly.Response, err error) {
		statusErr = utils.HandleHttpStatusError(r.StatusCode)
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

	if !parsed {
		return source.Article{}, nalarerrors.ErrArticleSelectorNotFound
	}

	if parseErr != nil {
		fmt.Println(parseErr)
		return source.Article{}, parseErr
	}

	article.URL = articleURL
	article.Source = k.Name()

	return article, nil
}

func (k *Kompas) Parse(h *colly.HTMLElement) (source.Article, error) {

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
	var date time.Time
	rawDt := h.ChildText("div.read__time")
	dtParts := strings.Split(rawDt, ",")
	if len(dtParts) >= 2 {
		upDate, _ := utils.ParseDate(strings.TrimSpace(dtParts[1]))
		date = upDate
	}
	article.PublishedAt = &date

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

func buildSearchUrl(query string, page int) string {
	q := url.Values{}
	q.Set("q", query)
	q.Set("type", "article")
	q.Set("page", strconv.Itoa(page))

	searchQuery := &url.URL{
		Scheme:   "https",
		Host:     "search.kompas.com",
		Path:     "/search",
		RawQuery: q.Encode(),
	}

	return searchQuery.String()

}

func (k *Kompas) fetchKompasResult(ctx context.Context, col *colly.Collector, query string, pageLimit int) ([]source.ArticleSearchPage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	sc := col.Clone()

	var (
		httpErr   error
		scrapeErr error
		lastPage  int
		current   *source.ArticleSearchPage
	)

	sc.OnError(func(_ *colly.Response, err error) {
		httpErr = err
	})

	sc.OnHTML("body", func(h *colly.HTMLElement) {
		h.DOM.Find("button.btn-main").Each(func(_ int, s *goquery.Selection) {
			if strings.ToLower(strings.TrimSpace(s.Text())) == "ubah kata kunci" {
				current.IsEmpty = true
			}
		})
	})

	// ambil link artikel (sesuaikan selector-nya dengan HTML Kompas)
	sc.OnHTML("div.articleItem", func(h *colly.HTMLElement) {
		if href := h.Request.AbsoluteURL(h.ChildAttr("a.article-link", "href")); href != "" {
			current.Links = append(current.Links, href)
		}
	})

	sc.OnHTML(".paging__link--last", func(h *colly.HTMLElement) {
		parsedUrl, err := url.Parse(h.Attr("href"))
		if err != nil {
			scrapeErr = nalarerrors.ErrInvalidURL
			return
		}

		lastPage, err = strconv.Atoi(parsedUrl.Query().Get("page"))
		if err != nil {
			scrapeErr = nalarerrors.ErrInvalidURL
		}
	})

	fetchPage := func(page int) (source.ArticleSearchPage, error) {
		httpErr, scrapeErr = nil, nil

		p := source.ArticleSearchPage{CurrentPage: page}
		current = &p

		if err := sc.Visit(buildSearchUrl(query, page)); err != nil {
			return source.ArticleSearchPage{}, err
		}
		if httpErr != nil {
			return source.ArticleSearchPage{}, httpErr
		}
		if scrapeErr != nil {
			return source.ArticleSearchPage{}, scrapeErr
		}

		if len(p.Links) == 0 {
			p.IsEmpty = true
		}
		return p, nil
	}

	first, err := fetchPage(1)
	if err != nil {
		return nil, err
	}
	if first.IsEmpty {
		return nil, nalarerrors.ErrArticleNotFound
	}

	if lastPage == 0 {
		lastPage = 1
	}
	total := min(lastPage, pageLimit)

	result := make([]source.ArticleSearchPage, 0, total)
	result = append(result, first)

	for page := 2; page <= total; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		p, err := fetchPage(page)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}

	return result, nil
}
