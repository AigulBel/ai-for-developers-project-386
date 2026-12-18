package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"my-cal-app/backend/internal/api"
	"my-cal-app/backend/internal/server"
)

//go:embed all:dist
var distFS embed.FS

func newHandler() http.Handler {
	mux := http.NewServeMux()

	subFS, err := fs.Sub(distFS, "dist")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("GET /", http.FileServer(http.FS(subFS)))

	return api.HandlerFromMux(api.NewStrictHandler(server.New(), nil), mux)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newHandler()))
}
