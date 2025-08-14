package router

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/mytheresa/go-hiring-challenge/app/catalog"
	"github.com/mytheresa/go-hiring-challenge/app/categories"
	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
)

func InitRouter(db *gorm.DB) *http.Server {
	// Initialize handlers
	cata := catalog.NewCatalogHandler(models.NewCatalogDB(db))
	cate := categories.NewCategoryHandler(models.NewCategoryDB(db))

	// Set up routing
	mux := mux.NewRouter() // Using mux router to allow path variables

	// Catalog routes
	mux.HandleFunc("/catalog", cata.HandleGetAll).Methods(http.MethodGet)
	mux.HandleFunc("/catalog/{code}", cata.HandleGet).Methods(http.MethodGet)

	// Category routes
	mux.HandleFunc("/category", cate.HandleGetAll).Methods(http.MethodGet)
	mux.HandleFunc("/category", cate.HandleAdd).Methods(http.MethodPost)

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: mux,
	}

	// Start the server
	go func() {
		log.Printf("Starting server on http://%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %s", err)
		}

		log.Println("Server stopped gracefully")
	}()

	return srv
}
