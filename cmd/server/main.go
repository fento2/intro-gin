package main

import (
	"fmt"
	config "intro-gin/cmd/internal/configs"
	"intro-gin/cmd/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// type Product struct {
// 	Name  string `json:"name"`
// 	Price int    `json:"price"`
// }

func main() {

	port := 8080

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	config.ConnectDatabase()

	r := routes.SetupRouter()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// r.GET("products/:id", func(c *gin.Context) {
	// 	//url paramas

	// 	id := c.Param("id")
	// 	fmt.Println(id)

	// 	//url query
	// 	page := c.DefaultQuery("page", "1")
	// 	category := c.Query("category")
	// 	fmt.Println(category)
	// 	fmt.Println(page)
	// })

	// r.POST("/products", func(c *gin.Context) {
	// 	//req body

	// 	var product Product

	// 	err := c.ShouldBindJSON(&product)

	// 	if err != nil {
	// 		fmt.Println(err.Error())
	// 		return
	// 	}

	// 	fmt.Println(product)
	// })

	r.Run((fmt.Sprintf(":%d", port)))
}
