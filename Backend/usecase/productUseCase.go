package usecase

import (
	"go-api/model"
	"go-api/repository"
)

type ProductUseCase struct {
	repository repository.ProductRepository
}

func NewProductUseCase(repo repository.ProductRepository) ProductUseCase {
	return ProductUseCase{
		repository: repo,
	}
}

// GetProducts retorna uma lista de produtos
func (pu *ProductUseCase) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

// CreateProduct cria um novo produto
func (pu *ProductUseCase) CreateProduct(product model.Product) (model.Product, error) {
	productId, err := pu.repository.CreateProduct(product)
	if err != nil {
		return model.Product{}, err
	}

	product.ID = productId

	return product, nil
}

// GetProductsById retorna um produto pelo seu ID
func (pu *ProductUseCase) GetProductsById(id_product int) (*model.Product, error) {
	product, err := pu.repository.GetProductsById(id_product)
	if err != nil {
		return nil, err
	}
	return product, nil
}

// DeleteProduct deleta um produto pelo seu ID
func (pu *ProductUseCase) DeleteProduct(id_product int) error {
	err := pu.repository.DeleteProduct(id_product)
	if err != nil {
		return err
	}
	return nil
}
