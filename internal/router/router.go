package router

import (
	// std
	"github.com/go-chi/chi/v5"
	"net/http"
	"net/url"

	// internal
	"github.com/Ilja-R/library-api-gateway/internal/config"
	"github.com/Ilja-R/library-api-gateway/internal/proxy"
)

func mount(r chi.Router, prefix string, target string) {
	u, _ := url.Parse(target)
	h := proxy.New(u)  // ваш http.Handler на базе httputil.NewSingleHostReverseProxy
	r.Mount(prefix, h) // chi сам срежет prefix для h
}

func Setup(cfg *config.Config) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mount(r, "/auth", cfg.AuthServiceURL)
	mount(r, "/api/library", cfg.LibraryServiceURL)

	return r
}
