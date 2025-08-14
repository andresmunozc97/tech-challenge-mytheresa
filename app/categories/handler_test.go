package categories

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Testing BD (BD in memory)
func setupTestDB(t *testing.T) *gorm.DB {
	// Create fake DB
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Could not open DB in memory: %v", err)
	}

	err = db.AutoMigrate(&models.Category{}, &models.Product{}, &models.Variant{})
	if err != nil {
		t.Fatalf("Could not migrate DB: %v", err)
	}

	// Insert fake data
	db.Exec("DELETE FROM product_categories")
	category := models.Category{Name: "Clothing", Code: "CAT001"}
	db.Create(&category)

	return db
}

// Simulate
func setupRouterAndDB(t *testing.T) *mux.Router {
	// First the DB
	db := setupTestDB(t)

	//Create handler
	cate := NewCategoryHandler(models.NewCategoryDB(db))

	//Now set up the router
	r := mux.NewRouter()
	r.HandleFunc("/category", cate.HandleGetAll).Methods(http.MethodGet)
	r.HandleFunc("/category", cate.HandleAdd).Methods(http.MethodPost)
	return r
}

// First endpoint GET /category
func TestOKGetAllResponse(t *testing.T) {
	t.Run("succesful http200 json response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/category", nil)
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Expected status code 200 OK")
		var resp GetAllResponse
		err := json.NewDecoder(w.Body).Decode(&resp)
		if err != nil {
			t.Errorf("Error while decoding response: %v", err)
		}
		if len(resp.Categories) != 1 {
			t.Errorf("Expected 1 category, obtained %d", len(resp.Categories))
		}
	})
}

// Second endpoint POST /category
func TestOKAddResponse(t *testing.T) {
	t.Run("succesful http200 json response", func(t *testing.T) {
		// First create the body of the request
		categoryData := Category{
			Code: "CAT005",
			Name: "Bags",
		}

		// Convert the body to JSON
		jsonBytes, err := json.Marshal(categoryData)
		if err != nil {
			t.Fatalf("Error while marshalling JSON: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/category", bytes.NewReader(jsonBytes))
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Expected status code 200 OK")
		var resp models.Category
		err = json.NewDecoder(w.Body).Decode(&resp)
		if err != nil {
			t.Errorf("Error while decoding response: %v", err)
		}
		if resp.Code != "CAT005" {
			t.Errorf("Category not created properly")
		}
	})
}

func TestErrorAddResponseMissingField(t *testing.T) {
	t.Run("http400 error response missing field", func(t *testing.T) {
		// First create the body of the request
		categoryData := Category{
			Code: "CAT005",
		}

		// Convert the body to JSON
		jsonBytes, err := json.Marshal(categoryData)
		if err != nil {
			t.Fatalf("Error while marshalling JSON: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/category", bytes.NewReader(jsonBytes))
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, "Expected status code 400 Bad Request")
	})
}

func TestErrorAddResponseInvalidJSON(t *testing.T) {
	t.Run("http400 error response invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/category", nil)
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, "Expected status code 400 Bad Request")
	})
}
