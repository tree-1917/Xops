package main

import (
	"github.com/unrolled/render"
	"log/slog"
	"net/http"
)

type PageData struct {
	OptionA  string
	OptionB  string
	Vote     string
	Hostname string
}

var rnd *render.Render

func init() {
	rnd = render.New(render.Options{
		Directory:  "templates",
		Extensions: []string{".html"},
	})
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		OptionA:  "Cats",
		OptionB:  "Dogs",
		Hostname: "container-123",
	}

	// Only handle POST votes
	if r.Method == http.MethodPost {
		vote := r.FormValue("vote") 
		data.Vote = vote
		slog.Info("Vote received", "vote", vote) 
	}

	// Render the page for both GET and POST
	if err := rnd.HTML(w, http.StatusOK, "indexPage", data); err != nil {
		slog.Error("Failed to render template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func main() {
	// Serve static files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Route for home page (GET and POST)
	http.HandleFunc("/", homeHandler)

	slog.Info("HTTP server running at :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		slog.Error("Cannot start server", "error", err)
	}
}


