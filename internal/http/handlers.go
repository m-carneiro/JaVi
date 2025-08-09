package httpx

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
)

type Server struct {
	DB   *gorm.DB
	Tmpl *template.Template
}

func (s *Server) Home(w http.ResponseWriter, r *http.Request) {
	var eps []struct {
		ID            uint
		SeasonNumber  int
		EpisodeNumber int
		Name          string
	}
	data := map[string]any{
		"Episodes": eps,
		"UserID":   "demo",
	}
	if err := s.Tmpl.ExecuteTemplate(w, "home.html", data); err != nil {
		log.Printf("template home error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *Server) ToggleEpisode(w http.ResponseWriter, r *http.Request) {
	_ = time.Now()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) RenderEpisodeItem(w http.ResponseWriter, ep any, watched bool) {
	if err := s.Tmpl.ExecuteTemplate(w, "partials/episode_item.html", map[string]any{
		"Ep":      ep,
		"UserID":  "demo",
		"Watched": watched,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
