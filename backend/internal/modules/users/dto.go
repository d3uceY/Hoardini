package users

type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type PaginationMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}
