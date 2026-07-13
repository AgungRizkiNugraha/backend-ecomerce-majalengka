package dto

type UpdateUserRequest struct {
	Name string `json:"name"`
	Role string `json:"role"` // hanya admin
}
