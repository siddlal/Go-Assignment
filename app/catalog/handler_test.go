package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

type mockRepo struct {
	products []models.Product
	total    int64
}

func (m *mockRepo) GetProducts(offset, limit int, category *string, priceLessThan *float64) ([]models.Product, int64, error) {
	return m.products, m.total, nil
}

func (m *mockRepo) GetProductByCode(code string) (*models.Product, error) {
	return nil, nil
}

func (m *mockRepo) GetCategories() ([]models.Category, error) {
	return nil, nil
}

func (m *mockRepo) CreateCategory(code, name string) (*models.Category, error) {
	return nil, nil
}

func TestHandleGetCatalog(t *testing.T) {
	repo := &mockRepo{
		total: 1,
		products: []models.Product{
			{
				Code:  "PROD001",
				Price: decimal.NewFromFloat(10.99),
			},
		},
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog?limit=10", nil)
	rr := httptest.NewRecorder()

	handler.HandleGet(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp["total"].(float64) != 1 {
		t.Fatalf("expected total=1, got %v", resp["total"])
	}
}
