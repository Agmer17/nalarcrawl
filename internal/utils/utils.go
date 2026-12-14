package utils

import (
	"fmt"
	"strings"
	"time"

	"github.com/Agmer17/nalarcrawl/nalarerrors"
)

func ParseDate(date string) (time.Time, error) {
	months := map[string]string{
		"Januari":   "January",
		"Februari":  "February",
		"Maret":     "March",
		"April":     "April",
		"Mei":       "May",
		"Juni":      "June",
		"Juli":      "July",
		"Agustus":   "August",
		"September": "September",
		"Oktober":   "October",
		"November":  "November",
		"Desember":  "December",
	}

	for id, en := range months {
		date = strings.Replace(date, id, en, 1)
	}

	return time.Parse("2 January 2006", date)
}

func HandleHttpStatusError(status int) error {
	switch status {
	case 403:
		return nalarerrors.ErrAccessDenied

	case 404:
		return nalarerrors.ErrArticleNotFound

	case 429:
		return nalarerrors.ErrTooManyRequests

	default:
		return fmt.Errorf(
			"%w: HTTP %d",
			nalarerrors.ErrHTTPStatusNotOK,
			status,
		)
	}
}
