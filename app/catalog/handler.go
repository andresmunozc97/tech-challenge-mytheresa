package catalog

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type Product struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type GetAllResponse struct {
	Products []Product `json:"products"`
}

type ProductDetails struct {
	Code     string           `json:"code"`
	Category string           `json:"category"`
	Variants []models.Variant `json:"variants"`
}

type GetDetailsResponse struct {
	Product ProductDetails `json:"product"`
}

type CatalogHandler struct {
	repo *models.CatalogDB
}

func NewCatalogHandler(r *models.CatalogDB) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	// First check the limit and offset parameters
	limitParam := r.URL.Query().Get("limit")
	if limitParam == "" { // Default to 10
		limitParam = "10"
	}
	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid limit param")
		return
	}
	if limit < 1 || limit > 100 {
		api.ErrorResponse(w, http.StatusBadRequest, "limit should be between 1 and 100")
		return
	}

	offsetParam := r.URL.Query().Get("offset")
	if offsetParam == "" { // Default to 0
		offsetParam = "0"
	}
	offset, err := strconv.Atoi(offsetParam)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid offset param")
		return
	}

	// Then check filter parameters
	category := r.URL.Query().Get("category")

	maxPriceParam := r.URL.Query().Get("maxPrice")
	var maxPrice float64
	if maxPriceParam != "" {
		maxPrice, err = strconv.ParseFloat(maxPriceParam, 64)
		if err != nil {
			api.ErrorResponse(w, http.StatusBadRequest, "invalid category param")
			return
		}
	}

	// In case there are more parameters to add in the future, it is easier to add them in an struct:
	filters := models.CatalogFilters{
		Category: category,
		MaxPrice: maxPrice,
	}

	// Now retrieve the corresponding data
	res, err := h.repo.GetAllProducts(offset, limit, filters)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		products[i] = Product{
			Code:     p.Code,
			Price:    p.Price.InexactFloat64(),
			Category: p.Category.Name,
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := GetAllResponse{
		Products: products,
	}

	api.OKResponse(w, response)
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	// First get the product ID
	vars := mux.Vars(r)
	productCode := vars["code"]

	// Now retrieve the corresponding data
	res, err := h.repo.GetProductDetails(productCode)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	product := ProductDetails{
		Code:     res.Code,
		Category: res.Category.Name,
		Variants: res.Variants,
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := GetDetailsResponse{
		Product: product,
	}

	api.OKResponse(w, response)
}
