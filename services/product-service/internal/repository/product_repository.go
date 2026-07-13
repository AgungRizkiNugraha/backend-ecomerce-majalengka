package repository

import (
	"product-service/internal/model"
	"strings"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db}
}

func (r *ProductRepository) Create(product *model.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepository) GetAll(
	search string,
	category string,
	sort string,
	minPrice string,
	maxPrice string,
	page int,
	limit int,
) ([]model.Product, error) {

	var products []model.Product

	offset := (page - 1) * limit

	query := r.db.
		Preload("Images").
		Preload("Category").
		Preload("Variants")

	// =====================
	// SEARCH
	// =====================

	if search != "" {

		query = query.Where(
			"LOWER(name) LIKE ?",
			"%"+strings.ToLower(search)+"%",
		)
	}

	// =====================
	// CATEGORY
	// =====================

	if category != "" {

		query = query.Where(
			"category_id = ?",
			category,
		)
	}

	// =====================
	// PRICE FILTER
	// =====================

	if minPrice != "" {

		query = query.Where(
			"price >= ?",
			minPrice,
		)
	}

	if maxPrice != "" {

		query = query.Where(
			"price <= ?",
			maxPrice,
		)
	}

	// =====================
	// SORTING
	// =====================

	switch sort {

	case "price_asc":
		query = query.Order("price asc")

	case "price_desc":
		query = query.Order("price desc")

	case "newest":
		query = query.Order("created_at desc")

	case "rating":
		query = query.Order("rating desc")
	}

	err := query.
		Limit(limit).
		Offset(offset).
		Find(&products).Error

	return products, err
}

func (r *ProductRepository) GetByID(id string) (model.Product, error) {

	var product model.Product

	err := r.db.
		Preload("Images").
		Preload("Category").
		Preload("Variants").
		First(&product, id).Error

	return product, err
}

func (r *ProductRepository) FindByID(
	id uint,
) (*model.Product, error) {

	var product model.Product

	err := r.db.Preload("Images").
		First(&product, id).Error

	return &product, err
}

func (r *ProductRepository) Update(
	product *model.Product,
) error {

	return r.db.Session(
		&gorm.Session{
			FullSaveAssociations: true,
		},
	).Updates(product).Error
}

func (r *ProductRepository) DeleteImages(
	productID uint,
) {

	r.db.Where(
		"product_id = ?",
		productID,
	).Delete(&model.ProductImage{})
}

func (r *ProductRepository) Delete(
	id uint,
) error {

	return r.db.Delete(
		&model.Product{},
		id,
	).Error
}

func (r *ProductRepository) CreateVariant(
	variant *model.Variant,
) error {

	return r.db.Create(variant).Error
}

func (r *ProductRepository) UpdateVariant(
	id uint,
	data map[string]interface{},
) error {

	return r.db.
		Model(&model.Variant{}).
		Where("id = ?", id).
		Updates(data).Error
}

func (r *ProductRepository) DeleteVariant(
	id uint,
) error {

	return r.db.
		Delete(&model.Variant{}, id).Error
}

func (r *ProductRepository) GetBySlug(
	slug string,
) (model.Product, error) {

	var product model.Product

	err := r.db.
		Preload("Images").
		Preload("Category").
		Preload("Variants").
		Where("slug = ?", slug).
		First(&product).Error

	return product, err
}
