package nalarcrawl

import (
	"context"

	"github.com/Agmer17/nalarcrawl/source"
	"github.com/gocolly/colly/v2"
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

	sc.cfg.logger.Debug("the currrent topic is ", "topic", topic)

	for _, v := range sc.cfg.sources {
		sc.cfg.logger.Info("crawling on ", "name", v.Name())
		rs, err := v.GetOneByTopic(ctx, topic, sc.collector)
		if err != nil {
			sc.cfg.logger.Error(
				"failed to get topic",
				"source", v.Name(),
				"error", err,
			)

			return result, err
		}

		result[v.Name()] = rs
	}

	sc.cfg.logger.Info("Successfully get the article data ",
		"count", len(result),
	)

	return result, nil
}
