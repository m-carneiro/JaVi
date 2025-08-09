package tmdb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const baseURL = "https://api.themoviedb.org/3"

type TMDBClient struct {
	APIKey string
}

func New() *TMDBClient {
	return &TMDBClient{
		APIKey: os.Getenv("TMDB_API_KEY"),
	}
}

func (c *TMDBClient) get(path string, v any) error {
	url := fmt.Sprintf("%s%s?api_key=%s&language=pt-BR", baseURL, path, c.APIKey)

	response, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error making GET request: %w", err)
	}
	defer response.Body.Close()

	return json.NewDecoder(response.Body).Decode(v)
}

type TVDetails struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Overview string `json:"overview"`
	Seasons  []struct {
		ID           int    `json:"id"`
		Name         string `json:"name"`
		EpisodeCount int    `json:"episode_count"`
		SeasonNumber int    `json:"season_number"`
	} `json:"seasons"`
}

type Episode struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	EpisodeNumber int    `json:"episode_number"`
	SeasonNumber  int    `json:"season_number"`
	AirDate       string `json:"air_date"`
}

func (c *TMDBClient) GetTVDetails(tvID int) (*TVDetails, error) {
	var out TVDetails
	if err := c.get(fmt.Sprintf("/tv/%d", tvID), &out); err != nil {
		return nil, err
	}

	fmt.Printf("Fetched TV details: %s (ID: %d)\n", out.Name, out.ID)
	return &out, nil
}

func (c *TMDBClient) GetSeasonEpisodes(tvID, seasonNumber int) ([]Episode, error) {
	var out struct {
		Episodes []Episode `json:"episodes"`
	}
	if err := c.get(fmt.Sprintf("/tv/%d/season/%d", tvID, seasonNumber), &out); err != nil {
		return nil, err
	}

	fmt.Printf("Fetched %d episodes for TV ID %d, Season %d\n", len(out.Episodes), tvID, seasonNumber)
	return out.Episodes, nil
}
