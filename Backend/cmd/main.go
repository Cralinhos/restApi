package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usecase"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	// CORS
	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	// Conexão com o banco de dados
	dbConnection, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}

	// Camada de repositório
	ProductRepository := repository.NewProductRepository(dbConnection)
	// Camada de usecase
	ProductUseCase := usecase.NewProductUseCase(ProductRepository)
	// Camada de controller
	productController := controller.NewProductController(ProductUseCase)

	// Rota de teste
	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// Rotas de produtos
	server.GET("/products", productController.GetProducts)                // Listar todos os produtos
	server.POST("/product", productController.CreateProduct)              // Criar um novo produto
	server.GET("/product/:productId", productController.GetProductsById)  // Obter produto por ID
	server.DELETE("/product/:productId", productController.DeleteProduct) // Deletar produto por ID

	server.Run(":8000")

}
