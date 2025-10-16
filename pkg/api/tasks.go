package api

import (
	"net/http"
	"strconv"

	"github.com/QuackNotQuack/final-project/pkg/db"
)

// TasksResp is a JSON response with tasks array
type TasksResp struct {
	Tasks []TaskDTO `json:"tasks"`
}

// TaskDTO is a string view for JSON
type TaskDTO struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// tasksHandler handles GET /api/tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, jsonErr{Error: "method not allowed"})
		return
	}

	const maxCount = 50

	search := r.URL.Query().Get("search")

	items, err := db.Tasks(maxCount, search)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: err.Error()})
		return
	}

	// Build DTO
	out := make([]TaskDTO, 0, len(items))
	for _, t := range items {
		out = append(out, TaskDTO{
			ID:      strconv.FormatInt(t.ID, 10),
			Date:    t.Date,
			Title:   t.Title,
			Comment: t.Comment,
			Repeat:  t.Repeat,
		})
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: out})
}
