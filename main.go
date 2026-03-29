package main

import (
	"log"
	"net/http"

	"explore-htmx-go/views"
)

func main() {
	mux := http.NewServeMux()
	staticFS := http.FileServer(http.Dir("public"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			handleIndex(w, r)
			return
		}
		staticFS.ServeHTTP(w, r)
	})

	log.Println("App listening on port 3000")
	if err := http.ListenAndServe(":3000", mux); err != nil {
		log.Fatal(err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = views.RenderHomePage(w)
}
