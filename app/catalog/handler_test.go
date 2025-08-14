package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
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

	db.Exec("DELETE FROM products")
	price, err := decimal.NewFromString("10.99")
	if err != nil {
		t.Fatalf("Could not create fake price: %v", err)
	}
	product := models.Product{
		Code:       "PROD001",
		Price:      price,
		CategoryID: category.ID,
	}
	db.Create(&product)

	db.Exec("DELETE FROM product_variants")
	priceVar1, err := decimal.NewFromString("0")
	if err != nil {
		t.Fatalf("Could not create fake price: %v", err)
	}
	priceVar2, err := decimal.NewFromString("5.99")
	if err != nil {
		t.Fatalf("Could not create fake price: %v", err)
	}
	db.Create(&models.Variant{ProductID: product.ID, Price: priceVar1, Name: "Variant A", SKU: "SKU001A"})
	db.Create(&models.Variant{ProductID: product.ID, Price: priceVar2, Name: "Variant B", SKU: "SKU001B"})

	return db
}

// Simulate
func setupRouterAndDB(t *testing.T) *mux.Router {
	// First the DB
	db := setupTestDB(t)

	//Create handler
	cat := NewCatalogHandler(models.NewCatalogDB(db))

	//Now set up the router
	r := mux.NewRouter()
	r.HandleFunc("/catalog", cat.HandleGetAll).Methods(http.MethodGet)
	r.HandleFunc("/catalog/{code}", cat.HandleGet).Methods(http.MethodGet)
	return r
}

// First endpoint GET /catalog
func TestOKGetAllResponse(t *testing.T) {
	t.Run("succesful http200 json response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Expected status code 200 OK")
		var resp GetAllResponse
		err := json.NewDecoder(w.Body).Decode(&resp)
		if err != nil {
			t.Errorf("Error while decoding response: %v", err)
		}
		if len(resp.Products) != 1 {
			t.Errorf("Expected 1 product, obtained %d", len(resp.Products))
		}
	})
}

func TestOKGetAllFilteredResponse(t *testing.T) {
	t.Run("succesful http200 json response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=10&offset=0&category=Clothing&maxPrice=10.99", nil)
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Expected status code 200 OK")
		var resp GetAllResponse
		err := json.NewDecoder(w.Body).Decode(&resp)
		if err != nil {
			t.Errorf("Error while decoding response: %v", err)
		}
		if len(resp.Products) != 1 {
			t.Errorf("Expected 1 product, obtained %d", len(resp.Products))
		}
	})
}

func TestErrorGetAllFilteredResponse(t *testing.T) {
	t.Run("http400 error response in filters", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=200", nil)
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, "Expected status code 400 Bad Request")
	})
}

// Second endpoint GET /catalog/{code}
func TestOKGetDetailsResponse(t *testing.T) {
	t.Run("succesful http200 json response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		w := httptest.NewRecorder()
		router := setupRouterAndDB(t)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Expected status code 200 OK")
		var resp GetDetailsResponse
		err := json.NewDecoder(w.Body).Decode(&resp)
		if err != nil {
			t.Errorf("Error while decoding response: %v", err)
		}
		if resp.Product.Code == "" {
			t.Errorf("Product not found")
		}
	})
}
