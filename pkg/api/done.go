package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuackNotQuack/final-project/pkg/db"
)

// doneTaskHandler handles POST
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, jsonErr{Error: "method not allowed"})
		return
	}

	idStr := strings.TrimSpace(r.URL.Query().Get("id"))
	if idStr == "" {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "id is required"})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "bad id"})
		return
	}

	// load task
	t, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "task not found"})
		return
	}

	// single-use: delete
	if strings.TrimSpace(t.Repeat) == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, struct{}{})
		return
	}

	// compute next date and update only date
	now := time.Now()
	next, err := NextDate(now, t.Date, t.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}
	if err := db.UpdateDate(next, id); err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
