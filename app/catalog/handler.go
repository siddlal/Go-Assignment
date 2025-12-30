package catalog

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type ProductRepository interface {
	GetProducts(
		offset, limit int,
		categoryCode *string,
		priceLessThan *float64,
	) ([]models.Product, int64, error)

	GetProductByCode(code string) (*models.Product, error)

	//Category APIs
	GetCategories() ([]models.Category, error)
	CreateCategory(code, name string) (*models.Category, error)
}

type CatalogHandler struct {
	repo ProductRepository
}

func NewCatalogHandler(r ProductRepository) *CatalogHandler {
	return &CatalogHandler{repo: r}
}

// GET /catalog
func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	offset := parseQueryInt(r, "offset", 0)
	limit := parseQueryInt(r, "limit", 10)

	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}

	// category filter
	var category *string
	if c := r.URL.Query().Get("category"); c != "" {
		category = &c
	}

	// price_less_than filter
	var priceLessThan *float64
	if p := r.URL.Query().Get("price_less_than"); p != "" {
		if v, err := strconv.ParseFloat(p, 64); err == nil {
			priceLessThan = &v
		}
	}

	products, total, err := h.repo.GetProducts(offset, limit, category, priceLessThan)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	api.OKResponse(w, map[string]any{
		"total":    total,
		"products": products,
	})
}

// GET /catalog/:code
func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/catalog/")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		api.ErrorResponse(w, http.StatusNotFound, "product not found")
		return
	}

	resp := ProductDetailResponse{
		Code:  product.Code,
		Price: product.Price.String(),
		Category: CategoryResponse{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
	}

	for _, v := range product.Variants {
		price := v.Price
		if price.IsZero() {
			price = product.Price
		}

		resp.Variants = append(resp.Variants, VariantResponse{
			SKU:   v.SKU,
			Price: price.String(),
		})
	}

	api.OKResponse(w, resp)
}

// DTOs
type ProductDetailResponse struct {
	Code     string            `json:"code"`
	Price    string            `json:"price"`
	Category CategoryResponse  `json:"category"`
	Variants []VariantResponse `json:"variants"`
}

type VariantResponse struct {
	SKU   string `json:"sku"`
	Price string `json:"price"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func parseQueryInt(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}
