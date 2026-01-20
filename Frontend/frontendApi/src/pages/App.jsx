import { useEffect, useState, useRef } from "react";
import "./App.css";
import api from "../services/api";
import Trash from "../assets/trash.svg";

function App() {
  const [products, setProducts] = useState([]);

    useEffect(() => {
    getProducts();
    
  }, []);

  const inputProduct = useRef();
  const inputPrice = useRef();

  async function getProducts() {
    const productsFromApi = await api.get("/products");

    setProducts(productsFromApi.data);
  }

  async function createProducts() {
    await api.post("/product", {
      name: inputProduct.current.value,
      price: Number(inputPrice.current.value),

    });

    getProducts()
  }

  
  async function deleteProducts(id) {
    console.log("ID enviado", id, typeof id)
    await api.delete(`/product/${id}`)
    getProducts();
  }

  return (
    <div className="container">
      <form action="">
        <h1>Cadastro de Produto</h1>
        <input
          name="nomeProduto"
          type="text"
          placeholder="Nome do Produto"
          ref={inputProduct}
        />
        <input
          name="precoProduto"
          type="number"
          min={0}
          placeholder="Preço do Produto"
          ref={inputPrice}
        />
        <button type="button" onClick={createProducts}>
          Cadastrar Produto
        </button>
      </form>
      <h2>Produtos Cadastrados</h2>
      {products.map((product) => (
        <div key={product.id_product} className="cardProdutos">
          <div>
            <p>
              <b>Nome do produto:</b> <span>{product.name}</span>
            </p>
            <p>
              <b>Preço do produto:</b> <span>{product.price}</span>
            </p>
          </div>
          <button onClick={() => deleteProducts(product.id_product)}>
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="28"
              height="28"
              fill="currentColor"
              class="bi bi-trash"
              viewBox="0 0 16 16"
            >
              <path d="M5.5 5.5A.5.5 0 0 1 6 6v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5m2.5 0a.5.5 0 0 1 .5.5v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5m3 .5a.5.5 0 0 0-1 0v6a.5.5 0 0 0 1 0z" />
              <path d="M14.5 3a1 1 0 0 1-1 1H13v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4h-.5a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1H6a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1h3.5a1 1 0 0 1 1 1zM4.118 4 4 4.059V13a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4.059L11.882 4zM2.5 3h11V2h-11z" />
            </svg>
          </button>
        </div>
      ))}
    </div>
  );
}

export default App;
