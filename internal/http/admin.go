package httpx

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/m-carneiro/JaVi/internal/db"
	"github.com/m-carneiro/JaVi/internal/tmdb"
	"github.com/m-carneiro/JaVi/internal/utils"
)

func (s *Server) ImportTMDBShow(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	tvID := utils.ToInt(idStr)

	client := tmdb.New()
	details, err := client.GetTVDetails(tvID)
	if err != nil {
		http.Error(w, "Failed to fetch TV details from TMDB", http.StatusInternalServerError)
		return
	}

	show := db.Show{Title: details.Name}
	s.DB.Create(&show)

	for _, season := range details.Seasons {
		for _, ep := range mustEpisodes(client, tvID, season.SeasonNumber) {
			var airDate time.Time
			if ep.AirDate != "" {
				if t, err := time.Parse("2006-01-02", ep.AirDate); err == nil {
					airDate = t
				}
			}
			s.DB.Create(&db.Episode{
				ShowID:        show.ID,
				SeasonNumber:  ep.SeasonNumber,
				EpisodeNumber: ep.EpisodeNumber,
				Name:          ep.Name,
				AirDate:       airDate,
			})
		}
		fmt.Fprintf(w, "Importado: %s", details.Name)
	}
}

func mustEpisodes(c *tmdb.TMDBClient, tvID, seasonNumber int) []tmdb.Episode {
	eps, _ := c.GetSeasonEpisodes(tvID, seasonNumber)
	return eps
}
