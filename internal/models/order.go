package models

// Like представляет лайк.
type Like struct {
	ID     int    `json:"id"`
	User   string `json:"user"`
	Target string `json:"target"`
}
