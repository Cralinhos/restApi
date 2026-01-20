# 🚀 REST API de Produtos em Go

Uma API RESTful completa desenvolvida em **Go (Golang)** para gerenciamento de produtos, utilizando **PostgreSQL** como banco de dados e seguindo os princípios de **Clean Architecture**.

## Índice

- [Sobre o Projeto](#sobre-o-projeto)
- [Tecnologias Utilizadas](#tecnologias-utilizadas)
- [Arquitetura](#arquitetura)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Pré-requisitos](#pré-requisitos)
- [Instalação e Configuração](#instalação-e-configuração)
- [Executando o Projeto](#executando-o-projeto)
- [Endpoints da API](#endpoints-da-api)
- [Exemplos de Uso](#exemplos-de-uso)
- [Banco de Dados](#banco-de-dados)
- [Docker](#docker)
- [Frontend](#frontend)

---

## Sobre o Projeto

Este projeto foi desenvolvido como parte dos meus estudos em Go, com o objetivo de praticar a criação de uma API REST completa utilizando Clean Architecture, integração com PostgreSQL e Docker.

### Funcionalidades

- Listar todos os produtos
- Buscar produto por ID
- Criar novo produto
- Deletar produto
- Validação de dados
- Tratamento de erros
- CORS configurado para integração com frontend
- Containerização com Docker

---

## Tecnologias Utilizadas

### Backend

- **[Go](https://golang.org/)** (v1.25.5) - Linguagem de programação
- **[Gin](https://github.com/gin-gonic/gin)** - Framework web HTTP
- **[PostgreSQL](https://www.postgresql.org/)** (v12) - Banco de dados relacional
- **[lib/pq](https://github.com/lib/pq)** - Driver PostgreSQL para Go
- **[Docker](https://www.docker.com/)** - Containerização
- **[Docker Compose](https://docs.docker.com/compose/)** - Orquestração de containers

### Bibliotecas Principais

- `github.com/gin-gonic/gin` - Framework web
- `github.com/gin-contrib/cors` - Middleware CORS
- `github.com/lib/pq` - Driver PostgreSQL
- `database/sql` - Interface padrão para bancos de dados SQL

---

## Arquitetura

O projeto segue os princípios da **Clean Architecture**, organizando o código em camadas bem definidas:

```
┌─────────────────────────────────────────┐
│          Controller Layer               │  ← Recebe requisições HTTP
│      (productController.go)             │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│          Use Case Layer                 │  ← Regras de negócio
│        (productUseCase.go)              │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│        Repository Layer                 │  ← Acesso aos dados
│     (productRepository.go)              │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│        Database Layer                   │  ← PostgreSQL
│          (conn.go)                      │
└─────────────────────────────────────────┘
```

### Camadas

1. **Controller** - Responsável por receber as requisições HTTP, validar parâmetros e retornar respostas
2. **Use Case** - Contém a lógica de negócio da aplicação
3. **Repository** - Gerencia a persistência e recuperação de dados do banco
4. **Database** - Configuração e conexão com o PostgreSQL
5. **Model** - Define as estruturas de dados (Product, Response)

---

## Estrutura do Projeto

```
CriandoAPIRest/
│
├── Backend/
│   ├── cmd/
│   │   └── main.go                    # Ponto de entrada da aplicação
│   │
│   ├── controller/
│   │   └── productController.go       # Controladores HTTP
│   │
│   ├── usecase/
│   │   └── productUseCase.go          # Lógica de negócio
│   │
│   ├── repository/
│   │   └── productRepository.go       # Acesso ao banco de dados
│   │
│   ├── model/
│   │   ├── product.go                 # Modelo de Produto
│   │   └── response.go                # Modelo de Resposta
│   │
│   ├── db/
│   │   └── conn.go                    # Conexão com PostgreSQL
│   │
│   ├── go.mod                         # Dependências do projeto
│   ├── go.sum                         # Checksums das dependências
│   ├── Dockerfile                     # Configuração Docker da API
│   └── docker-compose.yml             # Orquestração de containers
│
├── Frontend/
│   └── frontendApi/                   # Aplicação frontend
│
└── README.md                          # Este arquivo
```

---

## Pré-requisitos

Antes de começar, certifique-se de ter instalado:

- **[Go](https://golang.org/dl/)** (versão 1.25.5 ou superior)
- **[Docker](https://www.docker.com/get-started)** e **[Docker Compose](https://docs.docker.com/compose/install/)**
- **[Git](https://git-scm.com/)**
- **[PostgreSQL](https://www.postgresql.org/download/)** (opcional, se não usar Docker)

---

## Instalação e Configuração

### 1. Clone o repositório

```bash
git clone <url-do-repositorio>
cd CriandoAPIRest/Backend
```

### 2. Instale as dependências

```bash
go mod download
```

### 3. Configure o banco de dados

As configurações do banco estão em `db/conn.go`:

```go
const (
    host     = "go_db"        // Nome do container PostgreSQL
    port     = 5432           // Porta padrão do PostgreSQL
    user     = "postgres"     // Usuário do banco
    password = 1234           // Senha do banco
    dbname   = "postgres"     // Nome do banco de dados
)
```

> **Nota:** Se executar sem Docker, altere `host` para `localhost`

### 4. Crie a tabela de produtos

Execute o seguinte SQL no PostgreSQL:

```sql
CREATE TABLE product (
    id SERIAL PRIMARY KEY,
    product_name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL
);
```

---

## Executando o Projeto

### Opção 1: Com Docker (Recomendado)

```bash
# Entre no diretório Backend
cd Backend

# Inicie os containers
docker compose up -d

# Verifique os logs
docker compose logs -f go-app
```

A API estará disponível em: `http://localhost:8000`

### Opção 2: Sem Docker

```bash
# Entre no diretório Backend
cd Backend

# Execute a aplicação
go run cmd/main.go
```

### Parar os containers

```bash
docker compose down
```

### Reconstruir a imagem

```bash
docker compose up -d --build
```

---

## Endpoints da API

### Base URL

```
http://localhost:8000
```

### Endpoints Disponíveis

| Método   | Endpoint              | Descrição                          | Corpo da Requisição       |
| -------- | --------------------- | ---------------------------------- | ------------------------- |
| `GET`    | `/ping`               | Verifica se a API está funcionando | -                         |
| `GET`    | `/products`           | Lista todos os produtos            | -                         |
| `GET`    | `/product/:productId` | Busca um produto por ID            | -                         |
| `POST`   | `/product`            | Cria um novo produto               | JSON com `name` e `price` |
| `DELETE` | `/product/:productId` | Deleta um produto por ID           | -                         |

---

## Exemplos de Uso

### 1. Verificar se a API está funcionando

**Request:**

```bash
curl http://localhost:8000/ping
```

**Response:**

```json
{
  "message": "pong"
}
```

---

### 2. Listar todos os produtos

**Request:**

```bash
curl http://localhost:8000/products
```

**Response:**

```json
[
  {
    "id_product": 1,
    "name": "Arroz",
    "price": 50
  },
  {
    "id_product": 2,
    "name": "Feijão",
    "price": 15
  }
]
```

---

### 3. Buscar produto por ID

**Request:**

```bash
curl http://localhost:8000/product/1
```

**Response (Sucesso):**

```json
{
  "id_product": 1,
  "name": "Arroz",
  "price": 50
}
```

**Response (Produto não encontrado):**

```json
{
  "message": "Produto não foi encontrado na base de dados"
}
```

**Response (ID inválido):**

```json
{
  "message": "Id do produto precisa ser um número"
}
```

---

### 4. Criar um novo produto

**Request:**

```bash
curl -X POST http://localhost:8000/product \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Macarrão",
    "price": 7
  }'
```

**Response:**

```json
{
  "id_product": 3,
  "name": "Macarrão",
  "price": 7
}
```

---

### 5. Deletar um produto

**Request:**

```bash
curl -X DELETE http://localhost:8000/product/3
```

**Response (Sucesso):**

```json
{
  "message": "Produto deletado com sucesso"
}
```

**Response (Erro):**

```json
{
  "message": "Erro ao deletar o produto"
}
```

---

## Banco de Dados

### Estrutura da Tabela `product`

| Coluna         | Tipo          | Descrição                            |
| -------------- | ------------- | ------------------------------------ |
| `id`           | SERIAL        | Identificador único (chave primária) |
| `product_name` | VARCHAR(255)  | Nome do produto                      |
| `price`        | DECIMAL(10,2) | Preço do produto                     |

### Exemplo de Dados

```sql
INSERT INTO product (product_name, price) VALUES
  ('Arroz', 50),
  ('Feijão', 15),
  ('Macarrão', 7),
  ('Farinha', 12);
```

### Conectar ao PostgreSQL via Docker

```bash
docker exec -it go_db psql -U postgres -d postgres
```

---

## Docker

### Dockerfile

O projeto utiliza uma imagem oficial do Go para construir a aplicação:

```dockerfile
FROM golang:1.25.5

WORKDIR /go/src/app
COPY . .
EXPOSE 8000

RUN go build -o main cmd/main.go
CMD ["./main"]
```

### Docker Compose

O `docker-compose.yml` orquestra dois serviços:

1. **go-app** - Aplicação Go (porta 8000)
2. **go_db** - PostgreSQL (porta 5432)

```yaml
version: "3.9"

services:
  go-app:
    container_name: go-app
    image: apiportfolio
    build: .
    ports:
      - "8000:8000"
    depends_on:
      - go_db

  go_db:
    container_name: go_db
    image: postgres:12
    environment:
      POSTGRES_PASSWORD: 1234
      POSTGRES_USER: postgres
      POSTGRES_DB: postgres
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

volumes:
  pgdata: {}
```

### Comandos Docker Úteis

```bash
# Construir a imagem
docker build -t apiportfolio .

# Iniciar os containers
docker compose up -d

# Ver logs
docker compose logs -f

# Parar os containers
docker compose down

# Remover volumes (apaga dados do banco)
docker compose down -v

# Listar containers em execução
docker ps

# Acessar o container da API
docker exec -it go-app sh

# Acessar o PostgreSQL
docker exec -it go_db psql -U postgres
```

---

## Frontend

O projeto inclui uma aplicação frontend localizada em `Frontend/frontendApi/` que consome esta API.

### Configuração CORS

A API está configurada para aceitar requisições do frontend rodando em `http://localhost:5173`:

```go
server.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"http://localhost:5173"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
    AllowHeaders:     []string{"Origin", "Content-Type"},
    AllowCredentials: true,
}))
```

> **Nota:** Ajuste a URL em `AllowOrigins` se o frontend estiver em outra porta.

---

## Notas Importantes

### Validações Implementadas

- Validação de ID numérico nos endpoints de busca e deleção
- Validação de ID não nulo
- Tratamento de produto não encontrado
- Validação de JSON no corpo da requisição

### Tratamento de Erros

A API retorna códigos HTTP apropriados:

- `200 OK` - Requisição bem-sucedida
- `201 Created` - Produto criado com sucesso
- `400 Bad Request` - Dados inválidos na requisição
- `404 Not Found` - Produto não encontrado
- `500 Internal Server Error` - Erro no servidor

### Segurança

**Nota:** Este projeto é para fins educacionais. Em produção, considere usar variáveis de ambiente para credenciais, implementar autenticação/autorização e adicionar testes.

---

## Autor

Projeto desenvolvido durante meus estudos em backend com Go, integração com PostgreSQL e frontend em React.
