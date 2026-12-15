# CommerceCore — E-commerce REST API

CommerceCore is a RESTful E-commerce backend application built with **Go (Golang), PostgreSQL, and SQLx**. It follows a **Clean Layered Architecture** and the Repository Pattern to separate HTTP handling, business logic, and database operations.

The project demonstrates practical backend engineering practices, including JWT authentication, role-based access control (RBAC), password hashing, product management, server-side pagination, middleware, automated testing, Postman API testing, Docker containerization, and CI/CD with GitHub Actions.

The application follows a clear separation of responsibilities:

**Handler → Service → Repository → PostgreSQL**

This architecture improves maintainability, testability, and separation of concerns.

---

## 🚀 Key Features

| Feature | Description |
|---|---|
| User Management | User registration, login, and profile retrieval |
| Authentication | JWT-based authentication |
| Authorization | Role-Based Access Control (RBAC) |
| Password Security | Secure password hashing using bcrypt |
| Product Management | Create, retrieve, update, and delete products |
| Pagination | Server-side pagination for product listing |
| Database | PostgreSQL integration using SQLx |
| Connection Pooling | Database connection pool management |
| Rate Limiting | IP-based rate limiting middleware |
| Recovery Middleware | Centralized panic recovery |
| CORS | Cross-Origin Resource Sharing middleware |
| Logging | Centralized HTTP request logging |
| Database Migrations | SQL migrations during application startup |
| API Testing | Manual endpoint testing using Postman |
| Automated Testing | 25 test cases across Service, Repository, and Handler layers |
| Containerization | Docker and Docker Compose |
| CI/CD | GitHub Actions for automated validation and Docker image publishing |

---

## 🛠 Technology Stack

**Core Technologies**

- Language: Go (Golang)
- Database: PostgreSQL
- HTTP: Go standard library (`net/http`)
- Database Library: SQLx

**Libraries**

| Library | Purpose |
|---|---|
| `github.com/jmoiron/sqlx` | Database query handling |
| `github.com/joho/godotenv` | Environment configuration |
| `github.com/lib/pq` | PostgreSQL driver |
| `github.com/golang-jwt/jwt` | JWT authentication |
| `golang.org/x/crypto/bcrypt` | Password hashing |
| `github.com/rubenv/sql-migrate` | Database migrations |

---

## 🏗 Architecture

CommerceCore follows a layered architecture with clearly separated responsibilities.

```text
                 Client
                   |
                   v
             HTTP Handler
                   |
                   v
                Service
                   |
                   v
               Repository
                   |
                   v
               PostgreSQL
```

**Handler Layer**
- Handles incoming HTTP requests.
- Parses and validates request data.
- Calls the appropriate service methods.
- Returns HTTP responses.

**Service Layer**
- Implements business logic.
- Coordinates application operations.
- Communicates with repository interfaces.

**Repository Layer**
- Handles database operations.
- Executes SQL queries.
- Maps database results to domain models.

This separation allows business logic and database operations to be developed and tested independently.

---

## 📋 API Endpoints

### User Endpoints

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| POST | `/users` | Register a new user | Not required |
| POST | `/users/login` | Authenticate and receive JWT | Not required |
| GET | `/users/{id}` | Retrieve user details | Required |

### Product Endpoints

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| POST | `/products` | Create a product | Required |
| GET | `/products` | Retrieve paginated products | Not required |
| GET | `/products/{id}` | Retrieve a product by ID | Required |
| PUT | `/products/{id}` | Update a product | Required |
| DELETE | `/products/{id}` | Delete a product | Required |

Protected endpoints require a valid JWT access token. Authorization is handled through the application's access-control rules.

---

## 🧪 Testing

CommerceCore includes **25 automated test cases** across three application layers.

| Layer | Test Cases | Tested Operations |
|---|---:|---|
| Product Service | 4 | CreateProduct, GetAllProducts |
| User Service | 7 | Register, Login, GetByID |
| Product Repository | 5 | Create, GetByID, GetAll, Update, Delete |
| User Repository | 6 | Create, GetByID, GetByEmail |
| Product Handler | 3 | Success, Invalid JSON, Service Error |
| **Total** | **25** | |

**Testing Tools**

- Go standard `testing` package
- `go-sqlmock` for mocking database interactions
- `net/http/httptest` for HTTP handler testing

**Run all automated tests:**

```bash
go test ./... -v
```

The current test suite contains 25 passing test cases. Not every package or application method has test coverage yet.

### Manual API Testing with Postman

API endpoints were also manually tested using Postman to verify HTTP request and response behavior.

Testing activities include:

- User registration and login.
- JWT authentication for protected endpoints.
- User profile retrieval.
- Product creation and retrieval.
- Product update and deletion.
- Paginated product listing.
- Request payloads and HTTP response validation.
- Error responses for invalid requests.

Postman was used alongside automated Go tests to validate API behavior at the HTTP level.

---

## 🐳 Docker & Docker Compose

CommerceCore uses Docker to containerize the application and Docker Compose to run the API and PostgreSQL database together.

**Services:**

- API: CommerceCore application
- Database: PostgreSQL 17

**Run the application:**

```bash
docker compose up --build -d
```

**Check running containers:**

```bash
docker compose ps
```

**View API logs:**

```bash
docker compose logs api
```

**Stop the application:**

```bash
docker compose down
```

PostgreSQL data is persisted through a Docker volume.

---

## ⚙️ Local Setup

### Prerequisites

- Go 1.26.2
- PostgreSQL
- Git

### 1. Clone the repository

```bash
git clone https://github.com/khairozzaman91/CommerceCore.git

cd CommerceCore
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

Create a `.env` file in the project root and configure the database credentials, JWT secret, and HTTP port according to the project's configuration.

**Important:** Never commit `.env` or expose database passwords and JWT secrets.

### 4. Start PostgreSQL

Ensure PostgreSQL is running and the configured database is available.

### 5. Run the application

```bash
go run .
```

The application runs database migrations during startup and starts the HTTP server.

The default Docker Compose API address is:

```text
http://localhost:3000
```

For local execution, use the HTTP port configured in the environment.

---

## 🔄 CI/CD — GitHub Actions

CommerceCore uses GitHub Actions to automate code validation, testing, build verification, and Docker image publishing.

### CI Workflow

The CI pipeline performs the following steps:

1. Checks out the source code.
2. Sets up the configured Go version.
3. Verifies Go dependencies.
4. Checks Go formatting using `gofmt`.
5. Runs static analysis using `go vet ./...`.
6. Executes automated tests using `go test ./... -v`.
7. Builds the application using `go build ./...`.

### CD — Docker Image Publishing

After a successful CI run on the `main` branch, GitHub Actions builds and publishes the Docker image to Docker Hub.

Published image tags include:

- `latest`
- Git commit SHA

Docker Hub credentials are securely configured through GitHub repository secrets.

---

## 📁 Project Structure

```text
CommerceCore/
│
├── cmd/
├── config/
├── domain/
│   ├── product/
│   └── user/
├── dto/
├── infra/
│   └── db/
├── migrations/
├── repository/
│   ├── product/
│   └── user/
├── rest/
│   ├── handlers/
│   └── middlewares/
├── routes/
├── service/
│   ├── product/
│   └── user/
├── utils/
│
├── .github/
│   └── workflows/
│       └── ci.yml
│
├── .dockerignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── main.go
└── README.md
```

---

## 📄 License

This project is available for review and demonstration purposes. Please contact the author for licensing or usage terms.

---

## 👤 Author

**Md. Khairozzaman**

Go Backend Developer | Dhaka, Bangladesh

- GitHub: https://github.com/khairozzaman91
- LinkedIn: https://www.linkedin.com/in/md-khairozzaman
