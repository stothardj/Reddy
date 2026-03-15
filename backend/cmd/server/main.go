// server is the HTTP API server for the Reddy activities website.
// It serves the REST API and the Angular static frontend.
//
// Usage:
//
//	server -db ./activities.db [-port 8080] [-static ./frontend/dist]
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lain/reddy/backend/internal/collector"
	"github.com/lain/reddy/backend/internal/models"
	"github.com/lain/reddy/backend/internal/store"
)

func main() {
	dbPath := flag.String("db", "./activities.db", "path to SQLite database file")
	port := flag.String("port", "8080", "HTTP listen port")
	staticDir := flag.String("static", "./frontend/dist/reddy-frontend", "Angular dist directory")
	mcpCmd := flag.String("mcp", "rednote-mcp", "MCP server command for on-demand collection")
	mcpArgsStr := flag.String("mcp-args", "--stdio", "space-separated MCP server arguments")
	flag.Parse()

	// PORT env var overrides flag (Cloud Run sets this).
	if envPort := os.Getenv("PORT"); envPort != "" {
		*port = envPort
	}

	st, err := store.New(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)

	// REST API routes.
	r.Route("/api", func(r chi.Router) {
		r.Get("/activities", listActivities(st))
		r.Get("/activities/{id}", getActivity(st))
		r.Post("/collect", triggerCollect(st, *mcpCmd, strings.Fields(*mcpArgsStr)))
	})

	// Serve Angular SPA — all non-API paths fall through to index.html.
	r.Get("/*", spaHandler(*staticDir))

	srv := &http.Server{
		Addr:         ":" + *port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		log.Printf("listening on :%s", *port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	_ = srv.Shutdown(shutCtx)
}

// listActivities handles GET /api/activities?search=&tag=
func listActivities(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := models.ActivityFilter{
			Search: r.URL.Query().Get("search"),
			Tag:    r.URL.Query().Get("tag"),
		}
		activities, err := st.List(filter)
		if err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if activities == nil {
			activities = []*models.Activity{}
		}
		jsonOK(w, activities)
	}
}

// getActivity handles GET /api/activities/{id}
func getActivity(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "invalid id")
			return
		}
		a, err := st.Get(id)
		if err != nil {
			jsonError(w, http.StatusNotFound, err.Error())
			return
		}
		jsonOK(w, a)
	}
}

// triggerCollect handles POST /api/collect — runs the pipeline asynchronously.
func triggerCollect(st *store.Store, mcpCmd string, mcpArgs []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			if err := collector.Run(ctx, st, mcpCmd, mcpArgs); err != nil {
				log.Printf("collect error: %v", err)
			}
		}()
		jsonOK(w, map[string]string{"status": "collection started"})
	}
}

// spaHandler serves files from dir for exact matches, and index.html otherwise.
func spaHandler(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			http.ServeFile(w, r, path)
			return
		}
		// Try index.html for SPA routing.
		index := filepath.Join(dir, "index.html")
		if _, err := os.Stat(index); err == nil {
			http.ServeFile(w, r, index)
			return
		}
		http.NotFound(w, r)
	}
}

// corsMiddleware adds permissive CORS headers for local development.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

