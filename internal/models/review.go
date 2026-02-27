package models

type Review struct {
	ID      int    `json:"id"`
	Author  string `json:"author"`
	Content string `json:"content"`
	Rating  int    `json:"rating"`
}
