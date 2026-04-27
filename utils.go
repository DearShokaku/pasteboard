package main

import (
	"time"
)

func formatTimestamp(timestamp int64) string {
	t := time.Unix(timestamp, 0)
	now := time.Now()
	diff := now.Sub(t)

	if diff < time.Minute {
		return "刚刚"
	} else if diff < time.Hour {
		return formatDuration(diff) + "前"
	} else if diff < 24*time.Hour {
		return t.Format("15:04")
	} else if diff < 48*time.Hour {
		return "昨天 " + t.Format("15:04")
	} else if diff < 7*24*time.Hour {
		return t.Format("周一 15:04")
	} else {
		return t.Format("2006-01-02 15:04")
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "刚刚"
	} else if d < time.Hour {
		return string(rune(d/time.Minute)) + "分钟"
	} else if d < 24*time.Hour {
		return string(rune(d/time.Hour)) + "小时"
	} else {
		return string(rune(d/(24*time.Hour))) + "天"
	}
}

func truncateText(text string, maxLength int) string {
	if len(text) <= maxLength {
		return text
	}
	return text[:maxLength] + "..."
}
