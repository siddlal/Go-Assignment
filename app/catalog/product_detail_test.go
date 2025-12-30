package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type detailRepo struct {
	product *models.Product
}

func (d *detailRepo) GetProducts(int, int, *string, *float64) ([]models.Product, int64, error) {
	return nil, 0, nil
}

func (d *detailRepo) GetProductByCode(code string) (*models.Product, error) {
	return d.product, nil
}

func (d *detailRepo) GetCategories() ([]models.Category, error) {
	return nil, nil
}

func (d *detailRepo) CreateCategory(code, name string) (*models.Category, error) {
	return nil, nil
}

func TestProductDetailPriceInheritance(t *testing.T) {
	repo := &detailRepo{
		product: &models.Product{
			Code:  "PROD001",
			Price: decimal.NewFromFloat(10.99),
			Variants: []models.Variant{
				{SKU: "SKU1", Price: decimal.NewFromFloat(0)},
				{SKU: "SKU2", Price: decimal.NewFromFloat(12.99)},
			},
			Category: models.Category{
				Code: "CLOTHING",
				Name: "Clothing",
			},
		},
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	rr := httptest.NewRecorder()

	handler.HandleGetByCode(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp ProductDetailResponse
	err := json.Unmarshal(rr.Body.Bytes(), &resp)
	assert.NoError(t, err)

	assert.Equal(t, "PROD001", resp.Code)
	assert.Equal(t, "10.99", resp.Variants[0].Price) // inherited
	assert.Equal(t, "12.99", resp.Variants[1].Price) // override
}
