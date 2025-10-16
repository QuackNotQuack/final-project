package server

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/QuackNotQuack/final-project/pkg/api"
)

const defaultPort = "7540"

// getPort returns the HTTP port: TODO_PORT env or the default
func getPort() string {
	if p := os.Getenv("TODO_PORT"); p != "" {
		return p
	}
	return defaultPort
}

// Run starts HTTP server serving static files from ./web
// and registers API routes
func Run() error {
	webDir := "./web"

	fs := http.FileServer(http.Dir(webDir))
	mux := http.NewServeMux()

	// Register API routes
	api.Init(mux)

	// Static routes (root serves index.html)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "" {
			http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
			return
		}
		fs.ServeHTTP(w, r)
	})

	addr := ":" + getPort()
	log.Printf("Listening on %s, serving %s", addr, webDir)
	return http.ListenAndServe(addr, mux)
}
