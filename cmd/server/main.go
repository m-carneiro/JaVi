package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	tmpl "github.com/m-carneiro/JaVi"
	"github.com/m-carneiro/JaVi/internal/db"
	httpx "github.com/m-carneiro/JaVi/internal/http"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	database, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := database.AutoMigrate(&db.Show{}, &db.Episode{}, &db.UserEpisodeProgress{}); err != nil {
		log.Fatal(err)
	}

	t := tmpl.MustLoad()
	s := &httpx.Server{DB: database, Tmpl: t}

	r := chi.NewRouter()

	r.Get("/_health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	if _, err := os.Stat("static"); err == nil {
		fs := http.FileServer(http.Dir("static"))
		r.Handle("/static/*", http.StripPrefix("/static/", fs))
	}

	r.Get("/", s.Home)
	r.Post("/episodes/{id}/toggle", s.ToggleEpisode)

	r.Get("/admin/import/tmdb/{id}", s.ImportTMDBShow)

	log.Println("listening on :3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}
