package dto

type CreateCategoryRequest struct {
	Name string `form:"name"`
	Slug string `form:"slug"`
}
