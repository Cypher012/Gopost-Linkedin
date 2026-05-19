package state

import (
	"time"
)

type AppState struct {
	SelectedProject        string
	SelectedSeries         *Series
	AnalysisFiles          []AnalysisFile
	ClarificationQuestions []string
	ClarificationAnswers   []string
	GeneratedDraft         string

	SelectedImagePaths []string
	PublishedPostID    string
}

type AnalysisFile struct {
	Path     string
	Source   string
	Added    int
	Deleted  int
	Selected bool
}

type AuthConfig struct {
	AccessToken string    `json:"access_token"`
	TokenExpiry time.Time `json:"token_expiry"`
	LinkedInURN string    `json:"linkedin_urn"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
}

type SeriesType string

const (
	SeriesStructured SeriesType = "structured"
	SeriesOpenEnded  SeriesType = "open-ended"
	SeriesRandom     SeriesType = "random"
)

type Series struct {
	ID           string     `json:"id"`   // slug e.g "golang-concurrency"
	Name         string     `json:"name"` // "100 Days of Go Concurrency"
	Type         SeriesType `json:"type"`
	Total        int        `json:"total"`        // 100 (structured only, else 0)
	CurrentPost  int        `json:"current_post"` // increments each post
	CreatedAt    time.Time  `json:"created_at"`
	LastPostedAt time.Time  `json:"last_posted_at"`
	LastPostID   string     `json:"last_post_id"` // linkedin post URN
}

type RecentProject struct {
	Path       string    `json:"path"`
	LastUsedAt time.Time `json:"last_used_at"`
}
