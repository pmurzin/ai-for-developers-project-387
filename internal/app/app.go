// Package app wires the API server and the embedded frontend.
package app

import (
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/pmurzin/ai-for-developers-project-387/internal/api/apierrors"
	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
)

// New builds the application HTTP handler.
func New(handler api.Handler, staticFS fs.FS, logger *slog.Logger) (http.Handler, error) {
	apiServer, err := api.NewServer(handler,
		api.WithErrorHandler(apierrors.ErrorHandler(logger)),
		api.WithNotFound(apierrors.NotFound),
		api.WithMethodNotAllowed(apierrors.MethodNotAllowed),
	)
	if err != nil {
		return nil, fmt.Errorf("create API server: %w", err)
	}

	apiWithGuestNoteNormalization := normalizeGuestNoteRequest(apiServer)
	mux := http.NewServeMux()
	mux.Handle("/healthz", apiServer)
	mux.Handle("/api", apiWithGuestNoteNormalization)
	mux.Handle("/api/", apiWithGuestNoteNormalization)
	mux.HandleFunc("/docs", docsHandler)
	mux.HandleFunc("/openapi.yaml", openAPISpecHandler)
	mux.Handle("/", staticHandler(staticFS))

	return logRequests(mux, logger), nil
}

func staticHandler(fsys fs.FS) http.Handler {
	files := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if _, err := fs.Stat(fsys, name); err != nil {
			// SPA fallback: unknown non-file routes serve index.html.
			if strings.Contains(path.Base(name), ".") {
				http.NotFound(w, r)
				return
			}
			name = "index.html"
		}

		req := r.Clone(r.Context())
		if name == "index.html" {
			// FileServer redirects /index.html to ./; serve the index at root instead.
			req.URL.Path = "/"
		} else {
			req.URL.Path = "/" + name
		}
		files.ServeHTTP(w, req)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}
