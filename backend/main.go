package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"my-cal-app/backend/internal/db"
	"my-cal-app/backend/internal/server"
)

//go:embed all:dist
var distFS embed.FS

type spaHandler struct {
	fsys       fs.FS
	fileServer http.Handler
}

func newSPAHandler(fsys fs.FS) http.Handler {
	return &spaHandler{fsys: fsys, fileServer: http.FileServer(http.FS(fsys))}
}

func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name != "" {
		if info, err := fs.Stat(h.fsys, name); err == nil && !info.IsDir() {
			h.fileServer.ServeHTTP(w, r)
			return
		}
	}

	// Unknown non-API routes are handled by the client-side router.
	clone := r.Clone(r.Context())
	clone.URL.Path = "/"
	h.fileServer.ServeHTTP(w, clone)
}

func newHandler(apiHandler http.Handler, staticFS fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler)
	mux.Handle("/", newSPAHandler(staticFS))
	return mux
}

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	startupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.Migrate(startupCtx, databaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	pool, err := pgxpool.New(startupCtx, databaseURL)
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(startupCtx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	subFS, err := fs.Sub(distFS, "dist")
	if err != nil {
		log.Fatalf("embedded frontend: %v", err)
	}

	apiHandler := server.NewAPIHandler(server.New(pool))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(apiHandler, subFS),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Server listening on :%s", port)
	log.Fatal(httpServer.ListenAndServe())
}
