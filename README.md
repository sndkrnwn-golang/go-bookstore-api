# Go Bookstore API

REST API sederhana untuk aplikasi toko buku menggunakan Golang, Gin, MySQL, dan JWT Authentication.

## Features

- User Register
- User Login
- JWT Authentication
- Create Book
- Get All Books
- Get Book By ID
- Update Book
- Delete Book
- MySQL Integration
- Protected Routes Middleware

---

# Tech Stack

## Backend

- Golang
- Gin Gonic
- MySQL
- JWT
- bcrypt

---

# Project Structure

```bash
go-bookstore-api/
├── cmd/
│   └── main.go
├── internal/
│   ├── config/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── repository/
│   ├── routes/
│   ├── service/
│   └── utils/
├── .env
├── go.mod
└── README.md
```

---

# Installation

## 1. Clone Repository

```bash
git clone https://github.com/sndkrnwn-golang/go-bookstore-api.git
```

## 2. Enter Project

```bash
cd go-bookstore-api
```

## 3. Install Dependencies

```bash
go mod tidy
```

---

# Environment Variables

Create `.env` file in root project:

```env
DB_USER=root
DB_PASSWORD=
DB_HOST=localhost
DB_PORT=3306
DB_NAME=bookstore
JWT_SECRET=bookstore_super_secret_jwt_key_2026
```

---

# Database Setup

## Create Database

```sql
CREATE DATABASE bookstore;
```

## Create Users Table

```sql
CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255),
    email VARCHAR(255) UNIQUE,
    password VARCHAR(255)
);
```

## Create Books Table

```sql
CREATE TABLE books (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255),
    author VARCHAR(255),
    price DECIMAL(10,2),
    stock INT
);
```

---

# Run Application

```bash
go run cmd/main.go
```

Server:

```bash
http://localhost:8080
```

---

# API Endpoints

## Authentication

### Register

```http
POST /api/auth/register
```

Request Body:

```json
{
  "name": "Sandy",
  "email": "sandy@mail.com",
  "password": "123456"
}
```

---

### Login

```http
POST /api/auth/login
```

Request Body:

```json
{
  "email": "sandy@mail.com",
  "password": "123456"
}
```

Response:

```json
{
  "token": "JWT_TOKEN"
}
```

---

# Protected Routes

All book endpoints require JWT token.

Header:

```http
Authorization: Bearer JWT_TOKEN
```

---

# Books API

## Create Book

```http
POST /api/books
```

Body:

```json
{
  "title": "Atomic Habits",
  "author": "James Clear",
  "price": 150000,
  "stock": 20
}
```

---

## Get All Books

```http
GET /api/books
```

---

## Get Book By ID

```http
GET /api/books/:id
```

---

## Update Book

```http
PUT /api/books/:id
```

Body:

```json
{
  "title": "Clean Architecture",
  "author": "Robert C. Martin",
  "price": 200000,
  "stock": 15
}
```

---

## Delete Book

```http
DELETE /api/books/:id
```

---

# JWT Authentication Flow

1. User Register
2. User Login
3. Server Generate JWT Token
4. Client Send Token to Protected Routes
5. Middleware Validate Token

---

# Dependencies

## Gin

```bash
go get github.com/gin-gonic/gin
```

## JWT

```bash
go get github.com/golang-jwt/jwt/v5
```

## MySQL Driver

```bash
go get github.com/go-sql-driver/mysql
```

## bcrypt

```bash
go get golang.org/x/crypto/bcrypt
```

## godotenv

```bash
go get github.com/joho/godotenv
```

---

# Testing API

Recommended tools:

- Postman
- Insomnia

---

# Future Improvements

- Refresh Token
- Role Based Access
- Pagination
- Swagger Documentation
- Docker Support
- Unit Testing
- Clean Architecture
- File Upload
- Search & Filter Books

---

# Author

Sandy Kurniawan
