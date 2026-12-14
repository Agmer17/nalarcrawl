package nalarcrawl

import (
	"log/slog"
	"time"

	"github.com/Agmer17/nalarcrawl/news"
	"github.com/Agmer17/nalarcrawl/source"
)

type config struct {
	userAgent   string
	parallelism int
	delay       time.Duration
	sources     []source.NewsSource
	logger      *slog.Logger
}

func defaultConfig() config {
	return config{
		userAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0",
		parallelism: 10,
		delay:       0,
		logger:      newLogger(),
		sources:     news.All(),
	}
}

type Option func(*config)

func WithUserAgent(ua string) Option {
	return func(c *config) {
		c.logger.Info("Changing default user agent to : ",
			"agent", ua)
		c.userAgent = ua
	}
}

func WithDelay(d time.Duration) Option {
	return func(c *config) {
		c.logger.Info("Changing default delay to : ", "delay", d)
		c.delay = d
	}
}

func WithParallelism(n int) Option {
	return func(c *config) {
		c.logger.Info("Changing default pararelism to : ", "pararelism", n)
		c.parallelism = n
	}
}

func WithNewsResource(rs ...source.NewsSource) Option {
	return func(c *config) {
		c.sources = rs
	}
}
