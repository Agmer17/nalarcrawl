package nalarerrors

import (
	"errors"
)

var (
	// Input errors
	ErrInvalidQuery = errors.New("invalid query")
	ErrInvalidURL   = errors.New("invalid URL")
	ErrCollectorNil = errors.New("collector is nil")

	// Search errors
	ErrArticleNotFound        = errors.New("article not found")
	ErrSearchSelectorNotFound = errors.New("search selector not found")
	ErrSearchLinkEmpty        = errors.New("search result link is empty")

	// Article errors
	ErrArticleSelectorNotFound = errors.New("article selector not found")
	ErrArticleTitleNotFound    = errors.New("article title not found")
	ErrArticleBodyNotFound     = errors.New("article body not found")
	ErrArticleDateParseFailed  = errors.New("article date parse failed")
	ErrArticleParsingFailed    = errors.New("article parsing failed")

	// Request errors
	ErrRequestFailed         = errors.New("request failed")
	ErrRequestTimeout        = errors.New("request timeout")
	ErrHTTPStatusNotOK       = errors.New("unexpected HTTP status")
	ErrTooManyRequests       = errors.New("too many requests")
	ErrAccessDenied          = errors.New("access denied")
	ErrUnexpectedContentType = errors.New("unexpected content type")
)
