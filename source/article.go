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

type ArticleSearchPage struct {
	Links       []string `json:"links"`
	CurrentPage int      `json:"current_page"`
	IsEmpty     bool     `json:"is_empty"`
}
