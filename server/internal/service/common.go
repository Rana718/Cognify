package service

import (
	"strconv"
	"time"
)

func now() time.Time {
	return time.Now().UTC()
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func formatSetTime(at time.Time, timeZone string) string {
	loc := time.UTC
	if timeZone != "" {
		if parsed, err := time.LoadLocation(timeZone); err == nil {
			loc = parsed
		}
	}
	return at.In(loc).Format("02 Jan, 03:04 PM")
}

func endOfMonth() time.Time {
	n := now()
	return time.Date(n.Year(), n.Month()+1, 1, 0, 0, 0, 0, time.UTC).
		Add(-time.Millisecond)
}
