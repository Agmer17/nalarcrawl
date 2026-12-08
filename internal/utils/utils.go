package utils

import (
	"strings"
	"time"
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
