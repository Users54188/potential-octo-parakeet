package utils

import (
	"time"
)

func NowInShanghai() time.Time {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	return time.Now().In(loc)
}

func IsMarketOpen() bool {
	now := NowInShanghai()
	hour := now.Hour()
	minute := now.Minute()
	weekday := now.Weekday()

	if weekday == time.Saturday || weekday == time.Sunday {
		return false
	}

	timeMinutes := hour*60 + minute

	morningOpen := 9*60 + 30
	morningClose := 11*60 + 30
	afternoonOpen := 13*60
	afternoonClose := 15*60

	return (timeMinutes >= morningOpen && timeMinutes <= morningClose) ||
		(timeMinutes >= afternoonOpen && timeMinutes <= afternoonClose)
}

func FormatPrice(price float64) string {
	return ""
}

func FormatVolume(volume int64) string {
	return ""
}
