package models

type Log struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Level string `json:"level"`
}
