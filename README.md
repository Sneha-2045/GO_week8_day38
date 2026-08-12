# Day 3 — Docker Fundamentals and Containers

## Go Blog REST API with Gin, PostgreSQL, GORM and Docker

This project is a RESTful Blog API developed using **Go (Golang)** and **Gin**. PostgreSQL is used as the database and GORM is used as the ORM.

For Day 3, the application was containerized using **Docker** and **Docker Compose**. Docker Compose is used to run both the Go backend and PostgreSQL database together.

---

# 1. Project Objective

The main objective of Day 3 is to understand:

- Docker fundamentals
- Docker images
- Docker containers
- Dockerfile
- Multi-stage Docker builds
- Docker Compose
- Container networking
- Environment variables
- PostgreSQL containers
- Go application containerization
- REST API development
- Database integration

---

# 2. Technologies Used

| Technology | Purpose |
|------------|---------|
| Go | Backend programming language |
| Gin | REST API framework |
| PostgreSQL | Relational database |
| GORM | Go ORM |
| Docker | Application containerization |
| Docker Compose | Multi-container application |
| Git | Version control |

---

# 3. Features

The application provides complete CRUD functionality for blogs.

### Blog Operations

- Create a blog
- Get all blogs
- Get a single blog
- Update a blog
- Delete a blog

### Additional Features

- PostgreSQL database integration
- GORM ORM
- Automatic database migration
- Environment variable configuration
- Health check endpoint
- Docker containerization
- Multi-stage Docker build
- Docker Compose
- PostgreSQL container
- Backend container
- Container networking

---

# 4. Project Structure

```text
GO_day38/
│
├── config/
│   └── database.go
│
├── controllers/
│   └── blog_controller.go
│
├── models/
│   └── blog.go
│
├── routes/
│   └── blog_routes.go
│
├── .dockerignore
├── .env
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── main.go
└── README.md
