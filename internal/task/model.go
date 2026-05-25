package task

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Due   string `json:"due"`
}

type CreateRequest struct {
	Title string `json:"title"`
	Due   string `json:"due"`
}

type UpdateRequest struct {
	Title *string `json:"title"`
	Due   *string `json:"due"`
}
