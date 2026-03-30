package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/kerwin612/reef/internal/core"
	"github.com/kerwin612/reef/internal/core/config"
)

type Server struct {
	cfg     config.Server
	mux     *http.ServeMux
	server  *http.Server
	modules []core.Module
	console fs.FS
	token   string // runtime-updatable auth token
}

// SetToken updates the auth token at runtime. Empty string disables auth.
func (s *Server) SetToken(token string) {
	s.token = token
}

func New(cfg config.Server, console fs.FS) *Server {
	return &Server{cfg: cfg, mux: http.NewServeMux(), console: console, token: cfg.Token}
}

func (s *Server) Register(m core.Module) {
	s.modules = append(s.modules, m)
	prefix := fmt.Sprintf("/api/%s/", m.Name())
	s.mux.Handle(prefix, http.StripPrefix(strings.TrimSuffix(prefix, "/"),
		s.dynamicTokenAuth(moduleRouter(m))))
}

func (s *Server) Start() error {
	for _, m := range s.modules {
		slog.Info("starting module", "name", m.Name())
		if err := m.Start(); err != nil {
			return fmt.Errorf("start module %s: %w", m.Name(), err)
		}
	}

	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	if s.console != nil {
		s.mux.Handle("/", spaHandler(s.console))
	}

	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	slog.Info("reef server started", "addr", addr)
	go func() {
		if err := s.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
		}
	}()
	return nil
}

func (s *Server) Stop(ctx context.Context) {
	if s.server != nil {
		_ = s.server.Shutdown(ctx)
	}
	for _, m := range s.modules {
		_ = m.Stop()
	}
}

func moduleRouter(m core.Module) http.Handler {
	mux := http.NewServeMux()
	m.RegisterRoutes(mux)
	return mux
}

// dynamicTokenAuth checks s.token at request time (supports runtime updates).
func (s *Server) dynamicTokenAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.token == "" {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+s.token {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func spaHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "index.html"
		} else {
			path = strings.TrimPrefix(path, "/")
		}
		if _, err := fs.Stat(fsys, path); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}
