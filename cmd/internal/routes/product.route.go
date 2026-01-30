package routes

import (
	"intro-gin/cmd/internal/controllers"
	"intro-gin/cmd/internal/services"

	"github.com/gin-gonic/gin"
)

func ProductRouter(rg *gin.RouterGroup) {
	productService := services.NewProductService()

	productController := controllers.NewProductController(productService)

	product := rg.Group("/products")
	{
		product.GET("/", productController.GetAll)
	}
}
