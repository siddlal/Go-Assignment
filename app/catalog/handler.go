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
	) ([]models.Product, int64, error)

	GetProductByCode(code string) (*models.Product, error)
}

/*
type Response struct {
	Products []Product `json:"products"`
}

type Product struct {
	Code  string  `json:"code"`
	Price float64 `json:"price"`
}
*/

type CatalogHandler struct {
	repo ProductRepository
}

func NewCatalogHandler(r ProductRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	offset := parseQueryInt(r, "offset", 0)
	limit := parseQueryInt(r, "limit", 10)

	// clamp limit
	if limit < 1 {
		limit = 1
	}

	if limit > 100 {
		limit = 100
	}

	//category filter
	categoryParam := r.URL.Query().Get("category")
	var category *string
	if categoryParam != "" {
		category = &categoryParam
	}

	products, total, err := h.repo.GetProducts(offset, limit, category)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	api.OKResponse(w, map[string]any{
		"total":    total,
		"products": products,
	})

	// Map response
	/*products := make([]Product, len(res))
	for i, p := range res {
		products[i] = Product{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Products: products,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	*/

}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	// Extract product code from URL path
	code := strings.TrimPrefix(r.URL.Path, "/catalog/")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		api.ErrorResponse(w, http.StatusNotFound, "product not found")
		return
	}

	// Build response with price inheritance
	resp := ProductDetailResponse{
		Code:  product.Code,
		Price: product.Price.String(),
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

type ProductDetailResponse struct {
	Code     string            `json:"code"`
	Price    string            `json:"price"`
	Variants []VariantResponse `json:"variants"`
}

type VariantResponse struct {
	SKU   string `json:"sku"`
	Price string `json:"price"`
}

func parseQueryInt(r *http.Request, key string, defaultVal int) int {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultVal
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultVal
	}

	return parsed
}
