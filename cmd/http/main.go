package main

import (
	"joshuamURD/autorsha/controller"
	"joshuamURD/autorsha/services/generators"
	layout "joshuamURD/autorsha/templates/layouts"
	rsha "joshuamURD/autorsha/templates/rsha"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/csrf"
)

func up(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(csrf.Protect([]byte("32-byte-long-auth-key"),
		csrf.Secure(false),
		csrf.FieldName("_csrf"),
		csrf.TrustedOrigins([]string{"localhost:3000"}),
	))

	// Controllers
	rshaC := controller.RSHAFormController{}
	rshaC.Templates.Index = func(errors []string) controller.Renderer {
		return layout.Page(rsha.Index(errors))
	}
	rshaC.Services.RSHAGenerator = generators.NewRSHAGenerator()

	// Routes
	r.Get("/up", up)
	r.Get("/", rshaC.RSHA)
	r.Post("/rsha/process", rshaC.ProcessRSHA)

	server := &http.Server{
		Addr:           ":3000",
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
