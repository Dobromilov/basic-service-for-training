package models

// Order представляет заказ
type Order struct {
	ID       int    `json:"id"`
	Customer string `json:"customer"`
	Product  string `json:"product"`
	Quantity int    `json:"quantity"`
	Priority int    `json:"priority"`
}
