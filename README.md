# Car Lifecycle Manager

[![Build, Scan & Publish Docker image](https://github.com/mbasri/car-lifecycle-manager/actions/workflows/main.yml/badge.svg)](https://github.com/mbasri/car-lifecycle-manager/actions/workflows/main.yml)

**REST API CRUD for managing car lifecycle with Go, Gin, and GORM.**

> Tech Stack:
> * [Go 1.21+](https://golang.org/)
> * [Gin Web Framework](https://gin-gonic.com/)
> * [GORM ORM](https://gorm.io/)
> * [PostgreSQL](https://www.postgresql.org/)

## Prerequisites
* [Go 1.21+](https://golang.org/doc/install)
* [Docker](https://docs.docker.com/get-docker/)
* [PostgreSQL](https://www.postgresql.org/download/) (or use Docker)

## Usage

### Local Development
```bash
git clone https://github.com/mbasri/car-lifecycle-manager.git
cd car-lifecycle-manager
go mod download
go run main.go
```

### Test API
```bash
curl -X GET http://localhost:8080/api/v1/cars
curl -X POST http://localhost:8080/api/v1/cars \
  -H "Content-Type: application/json" \
  -d '{"make":"Toyota","model":"Camry","year":2023}'
```

### Docker
```bash
docker build -t car-lifecycle-manager .
docker run -p 8080:8080 car-lifecycle-manager
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/cars` | List all cars |
| GET | `/api/v1/cars/:id` | Get car by ID |
| POST | `/api/v1/cars` | Create new car |
| PUT | `/api/v1/cars/:id` | Update car |
| DELETE | `/api/v1/cars/:id` | Delete car |

## Ports & Volumes

| Port | Service |
|------|---------|
| 8080 | API Server |
| 5432 | PostgreSQL (Docker) |

## Author

* [**Mohamed BASRI**](https://github.com/mbasri)

## License

This is free and unencumbered software released into the public domain - see the [LICENSE](./LICENSE) file for details
