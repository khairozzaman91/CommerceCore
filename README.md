# E-commerce API (Go-based)

A scalable and high-performance RESTful API developed entirely using **Go (Golang)**. This project follows a clean **Layered Architecture (Repository Pattern)**, ensuring a clear separation between database operations, business logic, and API handling.

## 🚀 Key Features

* **Modular Architecture:** Designed with distinct `repo`, `rest`, `domain`, `infra`, and `config` layers for optimal code organization.
* **Efficient Database Handling:** Utilizes `sqlx` with **PostgreSQL** for robust and type-safe database interactions.
* **Security & Configuration:** Implements secure environment variable management using `godotenv`.
* **High Performance:** Leverages Go’s native speed and concurrency models.
* **Clean API Design:** Built to support standard REST operations for easy integration.

## 🛠 Technology Stack

* **Language:** Go (Golang)
* **Database:** PostgreSQL
* **Libraries:** * `sqlx` (Database Driver)
  * `godotenv` (Configuration Management)
  * `lib/pq` (Postgres driver)

## 🏗 Why this structure is effective?



This modular approach ensures that your project is **"production-ready"**. By separating your concerns (Layers), you can easily maintain, test, or swap out components without breaking the rest of your application.

## 📦 Getting Started

