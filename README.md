# CommerceCore — E-commerce REST API

A scalable, high-performance RESTful API built entirely in **Go (Golang)**. CommerceCore follows a clean, layered architecture (Repository Pattern) that cleanly separates database operations, business logic, and API handling — making the codebase easy to maintain, test, and extend.

The project was built to demonstrate production-ready backend engineering practices: every request flows through distinct **Handler**, **Service**, and **Repository** layers, so business rules never touch raw SQL and database logic never leaks into the API layer. This separation makes it straightforward to write unit tests for each layer in isolation, swap the database driver without touching business logic, or extend the API with new features without risking regressions elsewhere in the codebase.

Beyond core CRUD functionality, CommerceCore also handles the concerns a real-world e-commerce backend needs from day one — authentication and authorization, input validation, protection against API abuse, and centralized error recovery — rather than treating them as afterthoughts bolted on later.

---

## 🚀 Key Features

| Feature | Description |
|---|---|
| 🔐 **User Management** | Secure registration and login with JWT-based authentication |
| 📦 **Product Management** | Full CRUD operations with server-side pagination |
| 🛡️ **Security** | Password hashing with bcrypt + JWT token-based authorization |
| ⚡ **Performance** | Efficient, optimized database queries via `sqlx` and PostgreSQL |
| 🚦 **Rate Limiting** | Built-in protection against API abuse |
| 🩹 **Recovery Middleware** | Graceful error handling and centralized failure recovery |
| 🏗️ **Clean Architecture** | Well-organized layers (Handler → Service → Repository) for long-term maintainability |

---

## 🛠 Technology Stack

- **Language:** Go (Golang)
- **Database:** PostgreSQL
- **Router:** `net/http`

**Key Libraries:**

| Library | Purpose |
|---|---|
| `sqlx` | Database driver & query handling |
| `godotenv` | Environment/configuration management |
| `golang-jwt/jwt` | JWT authentication |
| `golang.org/x/crypto/bcrypt` | Password hashing |
| `rubenv/sql-migrate` | Database migrations |

---

## 📋 API Endpoints

### 👤 User

| Method | Endpoint | Description | Auth Required |
|---|---|---|---|
| `POST` | `/users` | Register a new user | No |
| `POST` | `/users/login` | Log in and receive JWT token | No |
| `GET` | `/users/{id}` | Get user details | ✅ Yes |

### 📦 Product

| Method | Endpoint | Description | Auth Required |
|---|---|---|---|
| `POST` | `/products` | Create a new product | ✅ Yes |
| `GET` | `/products` | Get all products (paginated) | No |
| `GET` | `/products/{id}` | Get a single product | ✅ Yes |
| `PUT` | `/products/{id}` | Update a product | ✅ Yes |
| `DELETE` | `/products/{id}` | Delete a product | ✅ Yes |

---

## ⚙️ Setup & Installation

### Prerequisites
- Go 1.20+ installed
- PostgreSQL running locally or remotely
- `goose` CLI installed for migrations

### Steps

**1. Clone the repository**
```bash
git clone https://github.com/yourusername/CommerceCore.git
cd CommerceCore
```

**2. Install dependencies**
```bash
go mod tidy
```

**3. Configure environment variables**

Create a `.env` file in the project root with your database credentials and JWT secret (see `.env.example` if available).

**4. Run database migrations**
```bash
goose -dir migrations postgres "user=postgres password=yourpassword dbname=ecommerce host=localhost port=5432 sslmode=disable" up
```

**5. Run the server**
```bash
go run main.go
```

The API will be available at `http://localhost:8080` (or your configured port).

---

## 🏗 Architecture Overview

```
Client Request
      ↓
   Handler Layer   →  Parses requests, validates input, formats responses
      ↓
   Service Layer   →  Business logic
      ↓
 Repository Layer  →  Database queries (PostgreSQL via sqlx)
```

This separation of concerns keeps each layer independently testable and makes it easy to swap out or extend individual components without affecting the rest of the system.

---

## 📄 License

This project is available for review and demonstration purposes. Please contact the author for licensing or usage terms.

---

## 👤 Author

**Md. Khairozzaman**
Go Backend Engineer | Dhaka, Bangladesh
[GitHub](https://github.com/khairozzaman91) | [LinkedIn](https://linkedin.com/in/md-khairozzaman-187048298)
