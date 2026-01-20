package model

// Product representa a estrutura de um produto
type Product struct {
	ID    int     `json:"id_product"` // ID do produto
	Name  string  `json:"name"`       // Nome do produto
	Price float64 `json:"price"`      // Preço do produto
}
