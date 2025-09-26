package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "supplier-api/docs" // swagger docs (after swag init)

	"supplier-api/internal/constants"
	"supplier-api/internal/controller"
	"supplier-api/internal/repository"
	"supplier-api/internal/service"
	"supplier-api/pkg/db"
)

// @title Supplier Management API
// @version 1.0
// @description API for Supplier Management mockup (list + summary).
// @host localhost:8080
func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		// example: "host=localhost user=postgres password=12345 dbname=postgres sslmode=disable"
		log.Fatal("DATABASE_DSN env required")
	}

	dbConn, err := db.NewPostgres(dsn)
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}

	repo := repository.NewSupplierRepo(dbConn)
	svc := service.NewSupplierService(repo)
	ctrl := controller.NewSupplierController(svc)

	r := gin.Default()

	// swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group(constants.APIBasePath)
	{
		api.GET("/suppliers", ctrl.GetSuppliers)                // constants.SuppliersPath
		api.GET("/suppliers/summary", ctrl.GetSuppliersSummary) // constants.SuppliersSummary
	}

	srvPort := os.Getenv("PORT")
	if srvPort == "" {
		srvPort = "8080"
	}

	log.Printf("starting server on :%s", srvPort)
	if err := r.Run(":" + srvPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
