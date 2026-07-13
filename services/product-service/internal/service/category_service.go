package service

import (
	"product-service/internal/model"
	"product-service/internal/repository"
	"strings"
)

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(
	r *repository.CategoryRepository,
) *CategoryService {

	return &CategoryService{r}
}

func categorySlug(text string) string {

	return strings.ReplaceAll(
		strings.ToLower(text),
		" ",
		"-",
	)
}

func (s *CategoryService) Create(
	name string,
) error {

	category := model.Category{
		Name: name,
		Slug: categorySlug(name),
	}

	return s.repo.Create(&category)
}

func (s *CategoryService) GetAll() (
	[]model.Category,
	error,
) {

	return s.repo.GetAll()
}

func (s *CategoryService) Update(
	id string,
	name string,
) error {

	data := map[string]interface{}{
		"name": name,
		"slug": categorySlug(name),
	}

	return s.repo.Update(id, data)
}

func (s *CategoryService) Delete(
	id string,
) error {

	return s.repo.Delete(id)
}
