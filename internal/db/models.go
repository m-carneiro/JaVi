package db

import "time"

type Show struct {
	ID    uint   `json:"id" gorm:"primaryKey"`
	Title string `json:"title" gorm:"not null"`
}

type Episode struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	ShowID        uint      `json:"show_id" gorm:"not null"`
	SeasonNumber  int       `json:"season_number" gorm:"not null"`
	EpisodeNumber int       `json:"episode_number" gorm:"not null"`
	Name          string    `json:"name" gorm:"not null"`
	AirDate       time.Time `json:"air_date" gorm:"not null"`
}

type UserEpisodeProgress struct {
	UserID    string     `json:"user_id" gorm:"primaryKey"`
	EpisodeID uint       `json:"episode_id" gorm:"primaryKey"`
	Watched   bool       `json:"watched" gorm:"not null"`
	WatchedAt *time.Time `json:"watch_time" gorm:"not null"`
}
