package handler

import (
	"strconv"

	"product-service/internal/service"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(
	s *service.ProductService,
) *ProductHandler {
	return &ProductHandler{s}
}

func (h *ProductHandler) Create(
	c *gin.Context,
) {

	name := c.PostForm("name")

	description := c.PostForm("description")

	price, _ := strconv.ParseFloat(
		c.PostForm("price"),
		64,
	)

	stock, _ := strconv.Atoi(
		c.PostForm("stock"),
	)

	categoryID64, _ := strconv.ParseUint(
		c.PostForm("category_id"),
		10,
		32,
	)

	categoryID := uint(categoryID64)

	// ====================
	// DIMENSION
	// ====================

	weight, _ := strconv.ParseFloat(
		c.PostForm("weight"),
		64,
	)

	length, _ := strconv.ParseFloat(
		c.PostForm("length"),
		64,
	)

	width, _ := strconv.ParseFloat(
		c.PostForm("width"),
		64,
	)

	height, _ := strconv.ParseFloat(
		c.PostForm("height"),
		64,
	)

	// ====================
	// DISCOUNT
	// ====================

	discountPriceStr := c.PostForm(
		"discount_price",
	)

	var discountPrice *float64

	if discountPriceStr != "" {

		val, _ := strconv.ParseFloat(
			discountPriceStr,
			64,
		)

		discountPrice = &val
	}

	// ====================
	// MULTI IMAGE
	// ====================

	form, _ := c.MultipartForm()

	files := form.File["images"]

	var imageURLs []string
	var thumbnail string

	for i, fileHeader := range files {

		file, _ := fileHeader.Open()
		defer file.Close()

		url, thumb, err :=
			h.service.UploadImage(file)

		if err != nil {

			c.JSON(500, gin.H{
				"error": err.Error(),
			})

			return
		}

		imageURLs = append(
			imageURLs,
			url,
		)

		if i == 0 {
			thumbnail = thumb
		}
	}

	err := h.service.Create(
		name,
		description,

		price,
		stock,

		categoryID,

		weight,
		length,
		width,
		height,

		discountPrice,

		thumbnail,
		imageURLs,
	)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{
		"message": "product created",
	})
}

func (h *ProductHandler) GetAll(
	c *gin.Context,
) {

	search := c.Query("search")

	category := c.Query("category")

	sort := c.Query("sort")

	minPrice := c.Query("min_price")

	maxPrice := c.Query("max_price")

	page, _ := strconv.Atoi(
		c.DefaultQuery("page", "1"),
	)

	limit, _ := strconv.Atoi(
		c.DefaultQuery("limit", "10"),
	)

	data, err := h.service.GetAll(
		search,
		category,
		sort,
		minPrice,
		maxPrice,
		page,
		limit,
	)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, data)
}

func (h *ProductHandler) GetByID(c *gin.Context) {

	id := c.Param("id")

	data, err := h.service.GetByID(id)

	if err != nil {
		c.JSON(404, gin.H{
			"error": "product not found",
		})
		return
	}

	c.JSON(200, data)
}

func (h *ProductHandler) Update(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	name := c.PostForm("name")
	description := c.PostForm("description")

	price, _ := strconv.ParseFloat(
		c.PostForm("price"),
		64,
	)

	stock, _ := strconv.Atoi(
		c.PostForm("stock"),
	)

	categoryID64, _ := strconv.ParseUint(
		c.PostForm("category_id"),
		10,
		32,
	)

	categoryID := uint(categoryID64)

	form, _ := c.MultipartForm()

	files := form.File["images"]

	var imageURLs []string
	var thumbnail string

	for i, fileHeader := range files {

		file, _ := fileHeader.Open()
		defer file.Close()

		url, thumb, err := h.service.UploadImage(file)

		if err != nil {
			c.JSON(500, gin.H{
				"error": err.Error(),
			})
			return
		}

		imageURLs = append(imageURLs, url)

		if i == 0 {
			thumbnail = thumb
		}
	}

	err := h.service.Update(
		uint(id),
		name,
		description,
		price,
		stock,
		categoryID,
		thumbnail,
		imageURLs,
	)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "product updated",
	})
}

func (h *ProductHandler) Delete(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	err := h.service.Delete(uint(id))

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "product deleted",
	})
}

func (h *ProductHandler) AddVariant(c *gin.Context) {

	productID, _ := strconv.Atoi(
		c.Param("id"),
	)

	var body struct {
		Name            string  `json:"name"`
		Value           string  `json:"value"`
		AdditionalPrice float64 `json:"additional_price"`
		Stock           int     `json:"stock"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {

		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	}

	err := h.service.AddVariant(
		uint(productID),
		body.Name,
		body.Value,
		body.AdditionalPrice,
		body.Stock,
	)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{
		"message": "variant added",
	})
}

func (h *ProductHandler) UpdateVariant(
	c *gin.Context,
) {

	variantID, _ := strconv.Atoi(
		c.Param("variantId"),
	)

	var body struct {
		Name            string  `json:"name"`
		Value           string  `json:"value"`
		AdditionalPrice float64 `json:"additional_price"`
		Stock           int     `json:"stock"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {

		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	}

	err := h.service.UpdateVariant(
		uint(variantID),
		body.Name,
		body.Value,
		body.AdditionalPrice,
		body.Stock,
	)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{
		"message": "variant updated",
	})
}

func (h *ProductHandler) DeleteVariant(
	c *gin.Context,
) {

	variantID, _ := strconv.Atoi(
		c.Param("variantId"),
	)

	err := h.service.DeleteVariant(
		uint(variantID),
	)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{
		"message": "variant deleted",
	})
}

func (h *ProductHandler) GetBySlug(
	c *gin.Context,
) {

	slug := c.Param("slug")

	data, err := h.service.GetBySlug(slug)

	if err != nil {

		c.JSON(404, gin.H{
			"error": "product not found",
		})

		return
	}

	c.JSON(200, data)
}
