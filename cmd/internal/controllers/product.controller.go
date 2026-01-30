package controllers

import (
	"intro-gin/cmd/internal/services"
	"intro-gin/cmd/models"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	Service *services.ProductService
}

func NewProductController(service *services.ProductService) *ProductController {
	return &ProductController{
		Service: service,
	}
}

func (ctr *ProductController) GetAll(c *gin.Context) {
	products, err := ctr.Service.GetAll()

	if err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"message": err,
			"data":    nil,
		})
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Get products successful",
		"data":    products,
	})
}

func (ctr *ProductController) Create(c *gin.Context) {
	var req *models.Product

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"message": err,
			"data":    nil,
		})

		return
	}

	if err := ctr.Service.Create(
		req.Name,
		req.Price,
		req.Stock,
	); err != nil {
		c.JSON(500, gin.H{
			"success": false,
			"message": err,
			"data":    nil,
		})
	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Create product successful",
		"data": gin.H{
			"name":  req.Name,
			"price": req.Price,
			"stock": req.Stock,
		},
	})
}
