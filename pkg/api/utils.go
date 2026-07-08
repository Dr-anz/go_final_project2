package api

import "time"

const layout = "20060102"

func afterNow(date, now time.Time) bool {
	return date.After(now)
}
