package links

import "time"

// Link is a URL saved in Linkdrop, with an optional note.
type Link struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
