package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()
	dbConnection, err := db.ConnectDb()
	if err != nil {
		panic(err)
	}



	//Repository
	ProductRepository := repository.NewProductRepository(dbConnection)
	//Usecases
	ProductUsecase := usecase.NewProductUsecase(ProductRepository)
	//Controllers
	ProductController := controller.NewProductController(ProductUsecase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})
	server.GET("/products", ProductController.GetProducts)
	server.POST("/products", ProductController.CreateProduct)
	server.GET("/products/:productId", ProductController.GetProductById)
	server.Run(":8000")
}
