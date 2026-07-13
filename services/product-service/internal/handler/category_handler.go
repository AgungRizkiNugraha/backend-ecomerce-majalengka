package handler

import (
	"product-service/internal/dto"
	"product-service/internal/service"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	service *service.CategoryService
}

func NewCategoryHandler(
	s *service.CategoryService,
) *CategoryHandler {

	return &CategoryHandler{s}
}

func (h *CategoryHandler) Create(
	c *gin.Context,
) {

	var req dto.CreateCategoryRequest

	if err := c.ShouldBind(&req); err != nil {

		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	}

	err := h.service.Create(req.Name)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}

	c.JSON(200, gin.H{
		"message": "category created",
	})
}

func (h *CategoryHandler) GetAll(
	c *gin.Context,
) {

	data, err := h.service.GetAll()

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, data)
}

func (h *CategoryHandler) Update(
	c *gin.Context,
) {

	id := c.Param("id")

	name := c.PostForm("name")

	err := h.service.Update(id, name)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "category updated",
	})
}

func (h *CategoryHandler) Delete(
	c *gin.Context,
) {

	id := c.Param("id")

	err := h.service.Delete(id)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "category deleted",
	})
}
