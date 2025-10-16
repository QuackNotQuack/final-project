package api

import "net/http"

// Init registers API handlers on the provided mux
func Init(mux *http.ServeMux) {
	// public
	mux.HandleFunc("/api/signin", signinHandler)
	mux.HandleFunc("/api/nextdate", nextDayHandler)

	// require auth when TODO_PASSWORD is set
	mux.HandleFunc("/api/task", auth(taskHandler))
	mux.HandleFunc("/api/tasks", auth(tasksHandler))
	mux.HandleFunc("/api/task/done", auth(doneTaskHandler))
}
