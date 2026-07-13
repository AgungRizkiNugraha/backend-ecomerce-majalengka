package service

import (
	"product-service/internal/model"
	"product-service/internal/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepository
}

func NewInventoryService(
	r *repository.InventoryRepository,
) *InventoryService {

	return &InventoryService{r}
}


func (s *InventoryService) CreateHistory(
	productID uint,
	historyType string,
	qty int,
	before int,
	after int,
	note string,
) error {

	data := model.InventoryHistory{
		ProductID: productID,

		Type: historyType,

		Qty: qty,

		StockBefore: before,
		StockAfter:  after,

		Note: note,
	}

	return s.repo.Create(&data)
}
