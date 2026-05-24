package profile

type Profile struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type CreateRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type UpdateRequest struct {
	Name  *string `json:"name"`
	Phone *string `json:"phone"`
}
