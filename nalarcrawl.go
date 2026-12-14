package nalarcrawl

import (
	"context"
	"sync"

	"github.com/Agmer17/nalarcrawl/source"
	"github.com/gocolly/colly/v2"
	"golang.org/x/sync/errgroup"
)

type Scrapper struct {
	cfg       config
	collector *colly.Collector
}

func newScrapper(cfg config) (*Scrapper, error) {
	cfg.logger.Info("INIT THE CRAWLER")

	c := colly.NewCollector(
		colly.UserAgent(cfg.userAgent),
	)

	for _, h := range cfg.sources {
		err := c.Limit(&colly.LimitRule{
			DomainGlob:  "*" + h.Host(),
			Parallelism: cfg.parallelism,
			Delay:       cfg.delay,
		})
		if err != nil {
			return nil, err
		}
	}

	return &Scrapper{
		cfg:       cfg,
		collector: c,
	}, nil
}

func Default() (*Scrapper, error) {
	return newScrapper(defaultConfig())
}

func New(opts ...Option) (*Scrapper, error) {
	cfg := defaultConfig()

	for _, opt := range opts {
		opt(&cfg)
	}

	return newScrapper(cfg)
}

func (sc *Scrapper) GetOneByTopic(ctx context.Context, topic string) (map[string]source.Article, error) {

	result := make(map[string]source.Article)
	var mu sync.Mutex

	sc.cfg.logger.Debug("the currrent topic is ", "topic", topic)

	g, ctx := errgroup.WithContext(ctx)

	g.SetLimit(sc.cfg.parallelism)
	for _, v := range sc.cfg.sources {
		g.Go(func() error {
			sc.cfg.logger.Info("crawling on ", "name", v.Name())

			rs, err := v.GetOneByTopic(ctx, sc.collector.Clone(), topic)
			if err != nil {
				sc.cfg.logger.Error("failed to get topic", "source", v.Name(), "error", err)
				return nil
			}

			mu.Lock()
			result[v.Name()] = rs
			mu.Unlock()
			return nil
		})
	}
	g.Wait()

	sc.cfg.logger.Info("Successfully get the article data ",
		"count", len(result),
	)

	return result, nil
}

func (sc *Scrapper) GetAllByTopic(ctx context.Context, topic string, maxPage int) (map[string][]source.Article, error) {

	result := make(map[string][]source.Article)
	var mu sync.Mutex

	sc.cfg.logger.Debug("the currrent topic is ", "topic", topic)

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(sc.cfg.parallelism)

	for _, v := range sc.cfg.sources {
		g.Go(func() error {
			sc.cfg.logger.Info("crawling on ", "name", v.Name())

			rs, err := v.GetAllByTopic(ctx, sc.collector.Clone(), topic, maxPage)
			if err != nil {
				sc.cfg.logger.Error("failed to get topic", "source", v.Name(), "error", err)
				return nil
			}

			mu.Lock()
			result[v.Name()] = rs
			mu.Unlock()
			return nil
		})
	}
	g.Wait()

	return result, nil

}
