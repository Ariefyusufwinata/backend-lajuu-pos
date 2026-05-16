# Architecture & Standardization Guide

This document defines the official architectural standards, development conventions, and engineering principles used in **Backend Lajuu POS**.

The project adopts a pragmatic combination of:

- Clean Architecture
- Domain-Driven Design (DDD)
- Repository Pattern
- Service Layer Pattern

The primary goals are:

- Scalability
- Maintainability
- Testability
- Security
- Clean and modular code structure

---

# Core Philosophy

## 1. Domain is the Core

Business logic must live exclusively inside:

```text
app/modules/core/domains/
```

The domain layer must remain independent from:

- HTTP frameworks (`gin`, `fiber`, etc.)
- Database drivers (`gorm`, `pgx`, `sqlx`, etc.)
- Encryption implementation details
- External third-party services

The domain should only focus on business rules and application behavior.

---

## 2. Dependency Injection

Never instantiate dependencies directly inside business logic.

Use constructor injection for:

- Repositories
- Services
- Database connections
- Loggers
- External clients

### Good Example

```go
func NewUserService(repo UserRepository) *Service {
    return &Service{
        repo: repo,
    }
}
```

### Bad Example

```go
func CreateUser() {
    repo := UserRepository{}
}
```

This improves:

- Testability
- Decoupling
- Maintainability
- Mocking support

---

## 3. Fail Fast & Return Early

Avoid deeply nested conditionals.

Use Go guard clauses and return errors immediately.

### Recommended

```go
if err != nil {
    return err
}
```

### Avoid

```go
if err == nil {
    if user != nil {
        if token != "" {
            ...
        }
    }
}
```

---

# Project Structure Standard

```text
app/
│
├── main.go
│
├── modules/
│   │
│   ├── config/
│   │   ├── authentication/
│   │   ├── database/
│   │   ├── encryption/
│   │   └── config.go
│   │
│   ├── core/
│   │   │
│   │   ├── domains/
│   │   │   ├── auth/
│   │   │   └── user/
│   │   │
│   │   ├── exception/
│   │   ├── logger/
│   │   ├── middleware/
│   │   └── utils/
│   │
│   └── routes/
│       └── api.go
│
└── storage/
    └── logs/
```

---

# Layer Responsibilities

## `modules/config/`

Responsible for global infrastructure initialization.

Includes:

- Database configuration
- Authentication configuration
- Encryption initialization
- Environment configuration

This layer acts as the application's outer infrastructure layer.

---

## `core/domains/`

The heart of the application.

Each domain must be isolated by business concern.

Example:

```text
domains/
├── auth/
└── user/
```

---

## Controller Layer

File:

```text
*_controller.go
```

Responsibilities:

- Handle HTTP requests
- Parse request payloads
- Validate incoming data
- Return standardized HTTP responses
- Call service layer

Controllers must remain thin.

### Forbidden

- Business calculations
- SQL queries
- Encryption logic

---

## Service Layer

File:

```text
*_service.go
```

Responsibilities:

- Business logic
- Data orchestration
- Domain rules
- Cross-domain coordination

Services should remain framework-independent.

### Forbidden

- Direct SQL queries
- HTTP contexts (`*gin.Context`)
- HTTP status codes

Services must only use:

- Standard Go structs
- Interfaces
- Primitive data types

---

## Repository Layer

File:

```text
*_repository.go
```

Responsibilities:

- Database interaction
- Query execution
- Data persistence

Repositories are the only layer allowed to communicate directly with the database.

### Forbidden

- HTTP response handling
- Business logic
- Returning HTTP status codes

Repositories should return:

```go
(data, error)
```

---

## Middleware Layer

Location:

```text
core/middleware/
```

Responsibilities:

- Authentication validation
- Payload encryption/decryption
- Request logging
- Rate limiting
- Request interception

Middleware acts as the gateway before requests enter the application core.

---

## Exception Layer

Location:

```text
core/exception/
```

Responsibilities:

- Standardized API error formatting
- Global error handling
- Consistent response structure

---

## Logger Layer

Location:

```text
core/logger/
```

Responsibilities:

- Structured application logging
- Error logging
- Request logging
- Audit support

---

## Utils Layer

Location:

```text
core/utils/
```

Responsibilities:

- Shared helper functions
- Generic reusable utilities

Utilities must remain stateless and reusable.

---

# Application Request Flow

All requests must follow a strict unidirectional flow.

```text
Client
   ↓
Route
   ↓
Middleware (Decrypt / Auth)
   ↓
Controller (Validation)
   ↓
Service (Business Logic)
   ↓
Repository (Database)
   ↓
Service
   ↓
Controller
   ↓
Middleware (Encrypt Response)
   ↓
Client
```

---

# Golden Rules

## Controllers

### Never:

- Execute SQL queries
- Handle business logic
- Perform encryption/decryption manually

---

## Services

### Never:

- Import HTTP frameworks
- Use `*gin.Context`
- Return HTTP status codes

---

## Repositories

### Never:

- Return HTTP responses
- Handle request validation
- Contain business logic

---

## Middleware

### Never:

- Execute business logic
- Access repository layer directly

---

# Encrypted Payload Standard

This project uses centralized payload encryption.

## Request Flow

1. Client sends encrypted payload
2. Middleware decrypts payload
3. Controller receives clean JSON
4. Service processes business logic
5. Response is encrypted again before returning to client

---

## Benefits

- Cleaner controllers
- Centralized cryptography
- Better maintainability
- Reduced security mistakes
- Transparent encryption system

---

# Naming Conventions

## File Naming

Use:

```text
snake_case.go
```

### Examples

```text
user_controller.go
auth_service.go
database.go
```

---

## Struct Naming

Use concise names.

### Good

```go
type Service struct {}
```

### Bad

```go
type UserService struct {}
```

Avoid package name stuttering.

---

## Interface Naming

Use descriptive names or `-er` suffix.

### Examples

```go
type UserRepository interface {}
type TokenGenerator interface {}
type PasswordHasher interface {}
```

---

## Package Naming

Use lowercase single-word packages whenever possible.

### Good

```text
auth
user
logger
utils
```

### Avoid

```text
UserModule
AuthPackage
```

---

# Testing Standards

Each domain should contain its own unit tests.

Example:

```text
auth_test.go
user_test.go
```

Recommended testing scope:

- Service layer
- Repository layer
- Utility functions

---

# API Standard Response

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

# Security Standards

Mandatory security practices:

- JWT Authentication
- Encrypted payload communication
- Environment variable isolation
- Structured logging
- Input validation
- Centralized error handling

Sensitive information must never be logged directly.

---

# Scalability Principles

To maintain scalability:

- Keep domains isolated
- Prefer interfaces over concrete implementations
- Avoid circular dependencies
- Separate infrastructure from business logic
- Keep services stateless whenever possible

---

# Final Notes

This architecture guide exists to maintain:

- Code consistency
- Long-term maintainability
- Team collaboration standards
- Predictable development patterns

All contributors should follow these standards consistently across the repository.