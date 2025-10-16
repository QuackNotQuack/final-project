package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuackNotQuack/final-project/pkg/db"
)

// taskHandler dispatches /api/task by HTTP method
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, jsonErr{Error: "method not allowed"})
	}
}

// getTaskHandler handles GET /api/task?id=<id>
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	t, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "task not found"})
		return
	}

	resp := TaskDTO{
		ID:      strconv.FormatInt(t.ID, 10),
		Date:    t.Date,
		Title:   t.Title,
		Comment: t.Comment,
		Repeat:  t.Repeat,
	}
	writeJSON(w, http.StatusOK, resp)
}

// updateTaskHandler handles PUT /api/task with JSON body
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      string `json:"id"`
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "invalid json"})
		return
	}

	// Checking id
	id, err := strconv.ParseInt(strings.TrimSpace(req.ID), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "bad id"})
		return
	}

	// Checking requirements
	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "title is required"})
		return
	}

	// Normalizing the date and checking repeat
	now := time.Now()
	date, err := normalizeAndCheckDate(now, strings.TrimSpace(req.Date), strings.TrimSpace(req.Repeat))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}

	// Saving to DB
	task := &db.Task{
		ID:      id,
		Date:    date,
		Title:   title,
		Comment: req.Comment,
		Repeat:  strings.TrimSpace(req.Repeat),
	}
	if err := db.UpdateTask(task); err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "task not found"})
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}

// deleteTaskHandler handles DELETE
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, struct{}{})
}
