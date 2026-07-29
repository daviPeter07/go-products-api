# Go Product API

API REST simples em Go para cadastro e consulta de produtos. Criada para estudo de desenvolvimento backend com Go, arquitetura em camadas e PostgreSQL.

## Tecnologias

- **Go 1.26**
- **Gin** (Web Framework)
- **PostgreSQL**
- **godotenv**
- **Docker & Docker Compose**

## Estrutura do Projeto

```text
├── cmd/
│   └── main.go              # Entrypoint da aplicação e rotas
├── controller/
│   └── product_controller.go # Recebe as requisições HTTP
├── usecase/
│   └── product_usecase.go    # Regras de negócio
├── repository/
│   └── product_repository.go # Comunicação com o PostgreSQL
├── model/
│   ├── product.go           # Struct do produto
│   └── response.go          # Struct de respostas HTTP
├── db/
│   └── conn.go              # Carrega o .env e conecta no banco
├── .env                     # Variáveis de ambiente
├── .env.example             # Modelo das variáveis
├── Dockerfile
└── docker-compose.yml
```

## Banco de Dados

Crie a tabela `products` no banco `go_db`:

```sql
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    product_name VARCHAR(255) NOT NULL,
    price NUMERIC(10, 2) NOT NULL
);
```

## Como Rodar

### Via Docker (Recomendado)

```bash
docker-compose up -d --build
```
A API ficará disponível em `http://localhost:8000`.

### Rodando Localmente

1. Suba apenas o PostgreSQL:
   ```bash
   docker-compose up -d go_db
   ```
2. Execute a API:
   ```bash
   go run cmd/main.go
   ```

## Rotas

| Método | Rota | Descrição |
| :--- | :--- | :--- |
| `GET` | `/ping` | Healthcheck |
| `GET` | `/products` | Lista todos os produtos |
| `GET` | `/products/:productId` | Busca um produto pelo ID |
| `POST` | `/products` | Cria um produto |

### Exemplos de Requisição

#### Criar Produto (`POST /products`)
```json
{
  "name": "Teclado Mecânico",
  "price": 250.00
}
```

#### Buscar por ID (`GET /products/1`)
```json
{
  "id_product": 1,
  "name": "Teclado Mecânico",
  "price": 250.00
}
```
