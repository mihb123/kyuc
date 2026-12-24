package app

import (
	"regexp"
	"strconv"
	"time"

	"github.com/mihb123/kyuc/internal/i18n"
)

var age = regexp.MustCompile(`^(\d+)(h|d|w|mo)$`)

func period(s string) (time.Time, time.Time, error) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	switch s {
	case "today", "hôm nay":
		return today, today.AddDate(0, 0, 1), nil
	case "yesterday", "hôm qua":
		return today.AddDate(0, 0, -1), today, nil
	}
	if m := age.FindStringSubmatch(s); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return now, now, err
		}
		switch m[2] {
		case "h":
			return now.Add(-time.Duration(n) * time.Hour), now, nil
		case "d":
			return now.AddDate(0, 0, -n), now, nil
		case "w":
			return now.AddDate(0, 0, -7*n), now, nil
		}
		return now.AddDate(0, -n, 0), now, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, t.AddDate(0, 0, 1), nil
	}
	if t, err := time.ParseInLocation("2006-01", s, time.Local); err == nil {
		return t, t.AddDate(0, 1, 0), nil
	}
	return now, now, i18n.Errorf("thời gian %q phải là 2026-11-01, 2026-11, 12h, 7d, 2w, 3mo, today hoặc yesterday", "time %q must look like 2026-11-01, 2026-11, 12h, 7d, 2w, 3mo, today or yesterday", s)
}

func since(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	from, _, err := period(s)
	return from.UnixMilli(), err
}

func until(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	from, to, err := period(s)
	if age.MatchString(s) {
		to = from
	}
	return to.UnixMilli(), err
}
