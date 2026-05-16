# 🚀 Backend Lajuu POS

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Architecture](https://img.shields.io/badge/Architecture-DDD%20%2F%20Clean-brightgreen)
![Framework](https://img.shields.io/badge/Framework-Gin-success)
![Database](https://img.shields.io/badge/Database-PostgreSQL%20%7C%20MySQL-blue)
![License](https://img.shields.io/badge/License-MIT-yellow)

A scalable and secure backend REST API built using **Golang** with a modular architecture approach inspired by:

- Clean Architecture
- Domain-Driven Design (DDD)
- Repository Pattern
- Service Layer Pattern

This project emphasizes:

- Scalability
- Maintainability
- Security
- Modular development
- Clean and reusable code

---

# 📚 Table of Contents

- [✨ Features](#-features)
- [🛠 Tech Stack](#-tech-stack)
- [📦 Installation](#-installation)
- [⚙️ Environment Configuration](#️-environment-configuration)
- [🚀 Running the Application](#-running-the-application)
- [🧪 Running Tests](#-running-tests)
- [📁 Project Structure](#-project-structure)
- [🏛 Architecture Overview](#-architecture-overview)
- [🔐 Security Features](#-security-features)
- [📡 API Standard Response](#-api-standard-response)
- [🧹 Development Commands](#-development-commands)
- [📖 Future Improvements](#-future-improvements)
- [🤝 Contributing](#-contributing)
- [📄 License](#-license)

---

# ✨ Features

- ✅ RESTful API Architecture
- ✅ JWT Authentication & Authorization
- ✅ Global Payload Encryption
- ✅ Modular Domain Structure
- ✅ Clean Architecture Pattern
- ✅ Repository & Service Layer Separation
- ✅ Middleware Support
- ✅ Structured Logging
- ✅ Environment-based Configuration
- ✅ Unit Testing Support
- ✅ Reusable Utilities & Helpers
- ✅ Database Abstraction Layer
- ✅ Error Standardization
- ✅ Swagger Documentation Support
- ✅ Scalable Project Structure

---

# 🛠 Tech Stack

| Technology | Description |
|---|---|
| Go 1.21+ | Main programming language |
| Gin Gonic | HTTP web framework |
| JWT | Authentication & authorization |
| PostgreSQL / MySQL | Relational database |
| Swagger | API documentation |
| Godotenv | Environment variable loader |
| Testify | Unit testing library |

---

# 📦 Installation

## 1. Clone Repository

```bash
git clone <repository-url>
cd backend-lajuu-pos
```

---

## 2. Install Dependencies

```bash
go mod tidy
```

---

# ⚙️ Environment Configuration

Create a `.env` file from the example template.

## Linux / macOS / Git Bash

```bash
cp .env.example .env
```

## Windows CMD

```cmd
copy .env.example .env
```

---

## Example `.env`

```env
APP_NAME=Backend Lajuu POS
APP_ENV=development
APP_PORT=8080

DB_DRIVER=postgres
DB_DSN=postgres://postgres:password@localhost:5432/lajuu?sslmode=disable

JWT_SECRET=super-secret-key
ENCRYPT_KEY=your-encryption-key

LOG_LEVEL=debug
```

---

# 🚀 Running the Application

Run the application using:

```bash
go run app/main.go
```

Application will run at:

```text
http://localhost:8080
```

---

# 🧪 Running Tests

Run all tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

Run coverage:

```bash
go test ./... -cover
```

---

# 📁 Project Structure

```text
BACKEND-LAJUU-POS
│
├── app/
│   ├── main.go
│   │
│   ├── modules/
│   │   │
│   │   ├── config/
│   │   │   ├── authentication/
│   │   │   │   └── authentication.go
│   │   │   │
│   │   │   ├── database/
│   │   │   │   └── database.go
│   │   │   │
│   │   │   ├── encryption/
│   │   │   │   └── encryption.go
│   │   │   │
│   │   │   └── config.go
│   │   │
│   │   ├── core/
│   │   │   │
│   │   │   ├── domains/
│   │   │   │   │
│   │   │   │   ├── auth/
│   │   │   │   │   ├── auth_controller.go
│   │   │   │   │   ├── auth_repository.go
│   │   │   │   │   ├── auth_service.go
│   │   │   │   │   └── auth_test.go
│   │   │   │   │
│   │   │   │   └── user/
│   │   │   │       ├── user_controller.go
│   │   │   │       ├── user_repository.go
│   │   │   │       ├── user_service.go
│   │   │   │       └── user_test.go
│   │   │   │
│   │   │   ├── exception/
│   │   │   │   └── exception.go
│   │   │   │
│   │   │   ├── logger/
│   │   │   │   └── logger.go
│   │   │   │
│   │   │   ├── middleware/
│   │   │   │   └── middleware.go
│   │   │   │
│   │   │   └── utils/
│   │   │       └── utils.go
│   │   │
│   │   └── routes/
│   │       └── api.go
│   │
│   └── storage/
│       └── logs/
│
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

---

# 🏛 Architecture Overview

This project uses a layered modular architecture.

## Architecture Pattern

- Clean Architecture
- Domain-Driven Design (DDD)
- Repository Pattern
- Service Layer Pattern

---

## Layer Responsibilities

| Layer | Responsibility |
|---|---|
| Controller | Handle HTTP requests and responses |
| Service | Handle business logic |
| Repository | Handle database operations |
| Middleware | Handle request validation and authentication |
| Config | Manage application configuration |
| Logger | Manage application logs |
| Exception | Handle standardized errors |
| Utils | Shared helper functions |

---

## Request Flow

```text
Client Request
      ↓
Middleware
      ↓
Controller
      ↓
Service
      ↓
Repository
      ↓
Database
```

---

# 🔐 Security Features

## Authentication

- JWT Bearer Authentication
- Protected route middleware
- Token validation

---

## Encryption

Supports encryption for:

- Request payloads
- Response payloads
- Sensitive data transfer

---

## Additional Security

- Environment variable isolation
- Input validation
- Structured error handling
- Middleware protection
- Secure logging

---

# 📡 API Standard Response

## Success Response

```json
{
  "code": 200,
  "data": []
}
```

---

## Error Response

```json
{
  "code": 400,
  "errors": []
}
```

---

## Server Response

```json
{
  "code": 500,
  "errors": []
}
```

---

# 🧹 Development Commands

## Run Application

```bash
go run app/main.go
```

---

## Format Code

```bash
go fmt ./...
```

---

## Static Analysis

```bash
go vet ./...
```

---

## Run Tests

```bash
go test ./...
```

---

## Build Binary

```bash
go build -o lajuu-pos app/main.go
```

---

# 📖 Future Improvements

Planned improvements for future versions:

- Docker Support
- CI/CD Pipeline
- Redis Integration
- Role-Based Access Control (RBAC)
- API Rate Limiting
- Refresh Token Support
- Audit Logging
- Monitoring & Metrics
- Multi Database Support
- gRPC Support

---

# 🤝 Contributing

Contributions are welcome.

## Contribution Steps

1. Fork the repository

2. Create feature branch

```bash
git checkout -b feature/your-feature-name
```

3. Commit changes

```bash
git commit -m "feat: add new feature"
```

4. Push changes

```bash
git push origin feature/your-feature-name
```

5. Open Pull Request

---

# 📄 License

This project is licensed under the MIT License.

---

# 👨‍💻 Authors & Contributors

Built with 🤍 using Golang and Clean Architecture principles.  
Designed for scalability, maintainability, and long-term performance.

## ✨ Core Team

- ⚡ 2NDK
- 🌸 ClaraMartha
- 🗡️ NeroOfDemon

> “Code is not just written — it is crafted.”