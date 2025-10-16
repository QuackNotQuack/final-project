package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFmt = "20060102"

// NextDate computes the next run date according to repeat rules.
// Returns the date in 20060102 format strictly after "now".
// Rules:
//   - "d N"  : every N days, 1 <= N <= 400
//   - "y"    : yearly (Feb 29 -> Mar 1 on non-leap years)
//   - "w a,b": nearest weekday(s), 1=Mon..7=Sun
func NextDate(now time.Time, dstart, repeat string) (string, error) {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	start, err := time.Parse(dateFmt, dstart)
	if err != nil {
		return "", err
	}

	// Compare by date only
	now = truncateToDate(now)

	parts := strings.Fields(repeat)
	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("bad format for d")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > 400 {
			return "", errors.New("bad days interval")
		}
		d := start
		for {
			d = d.AddDate(0, 0, n)
			if isAfterByDate(d, now) {
				return d.Format(dateFmt), nil
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", errors.New("bad format for y")
		}
		d := start
		origMonth, origDay := d.Month(), d.Day()
		for {
			d = d.AddDate(1, 0, 0)
			// Special case: Feb 29 -> Mar 1 when next year isn't leap
			if origMonth == time.February && origDay == 29 && d.Month() == time.February && d.Day() == 28 {
				d = d.AddDate(0, 0, 1) // 28 Feb -> 1 Mar
			}
			if isAfterByDate(d, now) {
				return d.Format(dateFmt), nil
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", errors.New("bad format for w")
		}
		allowed, err := parseWeekdays(parts[1])
		if err != nil {
			return "", err
		}
		d := start
		for {
			d = d.AddDate(0, 0, 1)
			if isAfterByDate(d, now) && allowed[weekday1to7(d)] {
				return d.Format(dateFmt), nil
			}
		}

	default:
		return "", errors.New("unsupported repeat")
	}
}

// isAfterByDate returns true if d > now comparing only by date (YYYYMMDD)
func isAfterByDate(d, now time.Time) bool {
	dd := d.Format(dateFmt)
	nn := now.Format(dateFmt)
	return dd > nn
}

// truncateToDate returns t truncated to local midnight
func truncateToDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// weekday1to7 converts Go's Sunday=0..Saturday=6 to 1=Mon..7=Sun
func weekday1to7(t time.Time) int {
	w := int(t.Weekday()) // 0..6, 0 = Sunday
	return (w+6)%7 + 1
}

func parseWeekdays(s string) ([8]bool, error) {
	var ok [8]bool
	parts := strings.Split(s, ",")
	if len(parts) == 0 {
		return ok, errors.New("empty weekday list")
	}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return ok, errors.New("bad weekday token")
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 7 {
			return ok, errors.New("weekday out of range")
		}
		ok[n] = true
	}
	return ok, nil
}

// nextDayHandler handles GET /api/nextdate
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	d := strings.TrimSpace(q.Get("date"))
	repeat := strings.TrimSpace(q.Get("repeat"))

	if d == "" || repeat == "" {
		http.Error(w, "bad params", http.StatusBadRequest)
		return
	}

	nowStr := strings.TrimSpace(q.Get("now"))
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.ParseInLocation(dateFmt, nowStr, time.Local)
		if err != nil {
			http.Error(w, "bad now param", http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, d, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(next))
}
