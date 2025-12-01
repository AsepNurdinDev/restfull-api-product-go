package main

import (
	"restful-api-go/controllers"
	"restful-api-go/models"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	// productHandler := controllers.NewProductHandler(db)
	router.LoadHTMLGlob("templates/*")
	models.ConnectDatabase()

	router.GET("/api/products", controllers.FindProduct)
	router.POST("/api/products", controllers.PostProduct)
	router.GET("/api/products/:id", controllers.FindProductById)
	router.GET("/products", controllers.RenderProductsPage)
	router.PUT("/api/products/:id", controllers.UpdateProduct)
	router.DELETE("/api/products/:id", controllers.DeleteProduct)

	router.Run()
}