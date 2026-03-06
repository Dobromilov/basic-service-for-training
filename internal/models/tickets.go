package models

type Status string

const (
	StatusNew       Status = "NEW"
	StatusPaid      Status = "PAID"
	StatusDone      Status = "DONE"
	StatusCancelled Status = "CANCELLED"
)

type Ticket struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status Status `json:"status"`
}
