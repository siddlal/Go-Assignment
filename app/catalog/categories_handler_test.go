package catalog

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
)

type categoryRepo struct{}

func (c *categoryRepo) GetProducts(int, int, *string, *float64) ([]models.Product, int64, error) {
	return nil, 0, nil
}

func (c *categoryRepo) GetProductByCode(string) (*models.Product, error) {
	return nil, nil
}

func (c *categoryRepo) GetCategories() ([]models.Category, error) {
	return []models.Category{
		{Code: "CLOTHING", Name: "Clothing"},
	}, nil
}

func (c *categoryRepo) CreateCategory(code, name string) (*models.Category, error) {
	return &models.Category{Code: code, Name: name}, nil
}

func TestGetCategories(t *testing.T) {
	handler := NewCatalogHandler(&categoryRepo{})

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rr := httptest.NewRecorder()

	handler.HandleGetCategories(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestCreateCategory(t *testing.T) {
	handler := NewCatalogHandler(&categoryRepo{})

	body, _ := json.Marshal(map[string]string{
		"code": "TEST",
		"name": "Test Category",
	})

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	handler.HandleCreateCategory(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}
