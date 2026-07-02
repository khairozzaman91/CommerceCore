# E-commerce API (Go-based)

A scalable and high-performance RESTful API developed entirely using Go (Golang). This project follows a clean Layered Architecture (Repository Pattern), ensuring a clear separation between database operations, business logic, and API handling.

## 🚀 Key Features

- **User Management**: Secure registration and login with JWT authentication
- **Product Management**: Full CRUD operations with pagination
- **Security**: Password hashing with bcrypt + JWT token-based authentication
- **Performance**: Efficient database queries with sqlx and PostgreSQL
- **Rate Limiting**: Protection against API abuse
- **Recovery Middleware**: Graceful error handling
- **Clean Architecture**: Well-organized layers for maintainability

## 🛠 Technology Stack

- **Language**: Go (Golang)
- **Database**: PostgreSQL
- **Libraries**:
  - `sqlx` (Database Driver)
  - `godotenv` (Configuration Management)
  - `golang-jwt/jwt` (JWT Authentication)
  - `golang.org/x/crypto/bcrypt` (Password Hashing)
  - `rubenv/sql-migrate` (Database Migration)
  - `net/http` (Router)

## 📋 API Endpoints

### User
- `POST /users` - Register
- `POST /users/login` - Login
- `GET /users/{id}` - Get User (Protected)

### Product
- `POST /products` - Create Product (Protected)
- `GET /products` - Get All Products
- `GET /products/{id}` - Get Product (Protected)
- `PUT /products/{id}` - Update Product (Protected)
- `DELETE /products/{id}` - Delete Product (Protected)

## 🛠 Setup

```bash
# Clone the repository
git clone https://github.com/yourusername/CommerceCore.git
cd CommerceCore

# Install dependencies
go mod tidy

# Run migrations
goose -dir migrations postgres "user=postgres password=2173 dbname=ecommerce host=localhost port=5432 sslmode=disable" up

# Run server
go run main.go
