package categories

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type Category struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type GetAllResponse struct {
	Categories []Category `json:"categories"`
}

type CategoryHandler struct {
	repo *models.CategoryDB
}

func NewCategoryHandler(r *models.CategoryDB) *CategoryHandler {
	return &CategoryHandler{
		repo: r,
	}
}

func (h *CategoryHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	res, err := h.repo.GetAllCategories()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	categories := make([]Category, len(res))
	for i, c := range res {
		categories[i] = Category{
			Code: c.Code,
			Name: c.Name,
		}
	}

	// Return the categories as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := GetAllResponse{
		Categories: categories,
	}

	api.OKResponse(w, response)
}

func (h *CategoryHandler) HandleAdd(w http.ResponseWriter, r *http.Request) {
	// First read JSON
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	// basic validation
	if strings.TrimSpace(category.Name) == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "category name is required")
		return
	}
	if strings.TrimSpace(category.Code) == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "category code is required")
		return
	}

	response, err := h.repo.CreateCategory(category)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	api.OKResponse(w, response) // Although a 200 OK response is acceptable, it is more suitable a 201 Created response
}
