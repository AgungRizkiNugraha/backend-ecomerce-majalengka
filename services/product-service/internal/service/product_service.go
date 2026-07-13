// =============================
// internal/service/product_service.go
// =============================
package service

import (
	"context"
	"encoding/json"
	"mime/multipart"
	"product-service/internal/model"
	"product-service/internal/repository"
	"product-service/pkg/storage"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type ProductService struct {
	repo             *repository.ProductRepository
	cloud            *storage.CloudinaryService
	inventoryService *InventoryService
	redis            *redis.Client
}

func NewProductService(
	r *repository.ProductRepository,
	c *storage.CloudinaryService,
	redis *redis.Client,
) *ProductService {

	return &ProductService{

		repo: r,

		cloud: c,

		redis: redis,
	}

}

func slugify(text string) string {
	return strings.ReplaceAll(
		strings.ToLower(text),
		" ",
		"-",
	)
}

func (s *ProductService) UploadImage(
	file multipart.File,
) (string, string, error) {

	return s.cloud.Upload(file)
}

func (s *ProductService) Create(
	name string,
	description string,

	price float64,
	stock int,

	categoryID uint,

	weight float64,
	length float64,
	width float64,
	height float64,

	discountPrice *float64,

	thumbnail string,
	imageURLs []string,
) error {

	product := model.Product{
		Name:        name,
		Slug:        slugify(name),
		Description: description,

		SKU: generateSKU(name),

		Price: price,
		Stock: stock,

		Status: "active",

		Weight: weight,

		Length: length,
		Width:  width,
		Height: height,

		DiscountPrice: discountPrice,

		CategoryID: categoryID,

		Thumbnail: thumbnail,
	}

	for _, img := range imageURLs {

		product.Images = append(
			product.Images,
			model.ProductImage{
				ImageURL: img,
			},
		)
	}

	err := s.repo.Create(&product)

	if err != nil {
		return err
	}

	// ====================
	// INVENTORY HISTORY
	// ====================

	s.inventoryService.CreateHistory(
		product.ID,
		"IN",
		stock,
		0,
		stock,
		"initial stock",
	)

	return nil
}

func (s *ProductService) GetAll(
	search string,
	category string,
	sort string,
	minPrice string,
	maxPrice string,
	page int,
	limit int,
) ([]model.Product, error) {

	return s.repo.GetAll(
		search,
		category,
		sort,
		minPrice,
		maxPrice,
		page,
		limit,
	)
}

func (s *ProductService) GetByID(
	id string,
) (model.Product, error) {

	ctx := context.Background()

	key := "product:" + id

	// cek redis

	cache, err := s.redis.Get(
		ctx,
		key,
	).Result()

	if err == nil {

		var product model.Product

		json.Unmarshal(
			[]byte(cache),
			&product,
		)

		return product, nil

	}

	// ambil database

	product, err := s.repo.GetByID(id)

	if err != nil {
		return product, err
	}

	data, _ := json.Marshal(product)

	// simpan cache 10 menit

	s.redis.Set(
		ctx,
		key,
		data,
		10*time.Minute,
	)

	return product, nil

}

func (s *ProductService) Update(
	id uint,
	name string,
	description string,
	price float64,
	stock int,
	categoryID uint,
	thumbnail string,
	imageURLs []string,
) error {

	product, err := s.repo.FindByID(id)

	if err != nil {
		return err
	}

	product.Name = name
	product.Description = description
	product.Price = price
	product.Stock = stock
	product.CategoryID = categoryID

	if thumbnail != "" {
		product.Thumbnail = thumbnail
	}

	// hapus gambar lama
	s.repo.DeleteImages(id)

	product.Images = []model.ProductImage{}

	for _, img := range imageURLs {

		product.Images = append(
			product.Images,
			model.ProductImage{
				ImageURL: img,
			},
		)
	}

	return s.repo.Update(product)
}

func (s *ProductService) Delete(
	id uint,
) error {

	return s.repo.Delete(id)
}

func (s *ProductService) AddVariant(
	productID uint,
	name string,
	value string,
	additionalPrice float64,
	stock int,
) error {

	variant := model.Variant{
		ProductID: productID,
		Name:      name,
		Value:     value,

		AdditionalPrice: additionalPrice,
		Stock:           stock,
	}

	return s.repo.CreateVariant(&variant)
}

func (s *ProductService) UpdateVariant(
	id uint,
	name string,
	value string,
	additionalPrice float64,
	stock int,
) error {

	data := map[string]interface{}{
		"name":             name,
		"value":            value,
		"additional_price": additionalPrice,
		"stock":            stock,
	}

	return s.repo.UpdateVariant(
		id,
		data,
	)
}

func (s *ProductService) DeleteVariant(
	id uint,
) error {

	return s.repo.DeleteVariant(id)
}

func generateSKU(name string) string {

	return strings.ToUpper(
		strings.ReplaceAll(name, " ", "-"),
	)
}

func (s *ProductService) GetBySlug(
	slug string,
) (model.Product, error) {

	return s.repo.GetBySlug(slug)
}
