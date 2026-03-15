package models

import "time"

// Activity represents a family-friendly activity near Palo Alto.
type Activity struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	SourceURL   string    `json:"source_url"`
	ImageURL    string    `json:"image_url,omitempty"`
	Location    string    `json:"location"`
	AgeMin      int       `json:"age_min"` // minimum age in years (0 = all ages)
	AgeMax      int       `json:"age_max"` // maximum age in years (0 = no upper limit)
	Tags        []string  `json:"tags"`
	CollectedAt time.Time `json:"collected_at"`
}

// ActivityFilter holds optional filters for listing activities.
type ActivityFilter struct {
	Search string
	Tag    string
}
