package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/thenlights/cert_web/internal/config"
	"github.com/thenlights/cert_web/internal/handler"
	"github.com/thenlights/cert_web/internal/humapi"
)

func main() {
	cfg := config.Load()
	api := humapi.NewClient(cfg.HumAPIURL)
	h := handler.New(api)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", h.Home)
	r.Post("/api/certificate/search", h.SearchCertificate)
	r.Get("/api/heartbeat", h.Heartbeat)

	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Cert Web listening on http://localhost%s (humapi: %s)", addr, cfg.HumAPIURL)
	log.Fatal(http.ListenAndServe(addr, r))
}
