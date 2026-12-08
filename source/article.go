package source

import "time"

type Article struct {
	URL          string     `json:"url"`
	Title        string     `json:"title"`
	Body         string     `json:"body"`
	Category     string     `json:"category"`
	Tags         []string   `json:"tags"`
	PublishedAt  *time.Time `json:"published_at"`
	QuotedPerson []string   `json:"quoted_person"`
	Source       string     `json:"source"`
}
