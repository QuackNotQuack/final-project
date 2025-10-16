package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuackNotQuack/final-project/pkg/db"
)

type jsonErr struct {
	Error string `json:"error"`
}
type jsonID struct {
	ID string `json:"id"`
}

// addTaskHandler handles POST /api/task JSON payload and creates a task
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}
	defer r.Body.Close()

	// Decode JSON into db.Task
	var t db.Task
	if err := json.Unmarshal(body, &t); err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}

	// Validate required fields
	t.Title = strings.TrimSpace(t.Title)
	if t.Title == "" {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "title is required"})
		return
	}

	// Normalize and validate date
	normDate, err := normalizeAndCheckDate(time.Now(), t.Date, t.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}
	t.Date = normDate

	// Insert into DB
	id, err := db.AddTask(&t)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}

	// Return {"id":"<id>"} as string
	writeJSON(w, http.StatusOK, jsonID{ID: intToString(id)})
}

// normalizeAndCheckDate fills/validates Date and validates
func normalizeAndCheckDate(now time.Time, date, repeat string) (string, error) {
	today := now.Format(dateFmt)

	date = strings.TrimSpace(date)
	repeat = strings.TrimSpace(repeat)

	// empty date -> today
	if date == "" {
		date = today
	} else {
		// validate 20060102
		if _, err := time.Parse(dateFmt, date); err != nil {
			return "", errors.New("bad date format (want 20060102)")
		}
	}

	// validate repeat if present (precompute next)
	var next string
	if repeat != "" {
		n, err := NextDate(now, date, repeat)
		if err != nil {
			return "", err
		}
		next = n
	}

	// shift only if date < today (строго в прошлом)
	if date < today {
		if repeat == "" {
			date = today
		} else {
			date = next
		}
	}
	return date, nil
}

// writeJSON sends JSON with proper content type and status code
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func intToString(n int64) string {
	return strconv.FormatInt(n, 10)
}
