package links

import "time"

// Link is a URL saved in Linkdrop, with an optional note.
type Link struct {
	ID        int64
	URL       string
	Note      string
	CreatedAt time.Time
}
