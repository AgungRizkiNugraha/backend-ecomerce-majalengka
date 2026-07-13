package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type ProductResponse struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Thumbnail string  `json:"thumbnail"`
	Stock     int     `json:"stock"`
	Status    string  `json:"status"`
	VariantID uint    `json:"variant_id"`
}

type VariantResponse struct {
	ID uint `json:"id"`

	Name string `json:"name"`

	Stock int `json:"stock"`
}

func GetProduct(productID uint) (*ProductResponse, error) {

	url := fmt.Sprintf(
		"%s/api/products/%d",
		os.Getenv("PRODUCT_SERVICE_URL"),
		productID,
	)

	resp, err := http.Get(url)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product not found")
	}

	var product ProductResponse

	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, err
	}

	return &product, nil
}
