# E-Commerce Backend API

A comprehensive, production-ready e-commerce backend system built with Go, demonstrating modern backend development practices and industry-standard architecture.

## 🚀 Features

### Core Services
- **User Management**: Registration, authentication, profile management
- **Product Catalog**: CRUD operations for products and categories
- **Order Management**: Order processing, status tracking, history
- **Payment Processing**: Stripe integration for secure payments
- **Inventory Management**: Stock tracking and management

### Technical Features
- **RESTful APIs**: Clean, well-documented REST endpoints
- **gRPC Services**: High-performance inter-service communication
- **JWT Authentication**: Secure token-based authentication
- **Database Integration**: PostgreSQL with migrations
- **Redis Caching**: Performance optimization
- **Third-party APIs**: Payment gateway integration
- **Middleware**: Logging, CORS, rate limiting, authentication
- **Testing**: Comprehensive unit and integration tests
- **Monitoring**: Prometheus metrics and health checks
- **Documentation**: Swagger/OpenAPI documentation

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   API Gateway   │    │   User Service  │    │ Product Service │
│   (REST/HTTP)   │    │     (gRPC)      │    │     (gRPC)      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
         ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
         │  Order Service  │    │ Payment Service │    │ Inventory Svc   │
         │     (gRPC)      │    │     (gRPC)      │    │     (gRPC)      │
         └─────────────────┘    └─────────────────┘    └─────────────────┘
                                 │
         ┌─────────────────────────────────────────────────────────────────┐
         │                    Infrastructure                                │
         │  PostgreSQL  │  Redis  │  Prometheus  │  Docker  │  Migrations  │
         └─────────────────────────────────────────────────────────────────┘
```

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL
- **Cache**: Redis
- **Authentication**: JWT
- **Payment**: Stripe API
- **Communication**: gRPC, REST
- **Monitoring**: Prometheus
- **Documentation**: Swagger
- **Testing**: Testify
- **Containerization**: Docker
- **Migration**: golang-migrate

## 📁 Project Structure

```
ecommerce-backend/
├── cmd/
│   ├── api/                 # REST API server
│   ├── user-service/        # User microservice
│   ├── product-service/     # Product microservice
│   ├── order-service/       # Order microservice
│   └── payment-service/     # Payment microservice
├── internal/
│   ├── auth/               # Authentication logic
│   ├── config/             # Configuration management
│   ├── database/           # Database connection and models
│   ├── handlers/           # HTTP handlers
│   ├── middleware/         # Custom middleware
│   ├── models/             # Data models
│   ├── services/           # Business logic
│   └── utils/              # Utility functions
├── pkg/
│   ├── grpc/              # gRPC client/server code
│   └── proto/             # Protocol buffer definitions
├── migrations/            # Database migrations
├── tests/                # Test files
├── docker/               # Docker configurations
├── docs/                 # API documentation
└── scripts/              # Build and deployment scripts
```

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 13+
- Redis 6+
- Docker (optional)

### Installation

1. **Clone the repository**
```bash
git clone <repository-url>
cd ecommerce-backend
```

2. **Install dependencies**
```bash
go mod download
```

3. **Set up environment variables**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run database migrations**
```bash
make migrate-up
```

5. **Start the services**
```bash
# Start all services
make run-all

# Or start individual services
make run-api
make run-user-service
make run-product-service
```

## 📚 API Documentation

Once the server is running, visit:
- Swagger UI: `http://localhost:8080/swagger/index.html`
- API Docs: `http://localhost:8080/docs`

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run integration tests
make test-integration
```

## 📊 Monitoring

- **Health Check**: `GET /health`
- **Metrics**: `GET /metrics` (Prometheus format)
- **Ready Check**: `GET /ready`

## 🐳 Docker

```bash
# Build and run with Docker Compose
docker-compose up --build

# Run in production mode
docker-compose -f docker-compose.prod.yml up
```

## 🔧 Development

### Code Generation
```bash
# Generate gRPC code
make gen-proto

# Generate Swagger docs
make gen-swagger

# Generate mocks for testing
make gen-mocks
```

### Database Operations
```bash
# Create new migration
make migration name=create_users_table

# Run migrations
make migrate-up

# Rollback migrations
make migrate-down
```

## 🌟 Key Learning Outcomes

This project demonstrates:

1. **Backend Development**: Building scalable REST APIs and microservices
2. **Database Design**: Relational database modeling and migrations
3. **Authentication**: JWT-based security implementation
4. **Third-party Integration**: Payment gateway and external API integration
5. **Testing**: Unit testing, integration testing, and mocking
6. **Performance**: Caching strategies and optimization techniques
7. **Monitoring**: Application metrics and health monitoring
8. **DevOps**: Containerization and deployment practices
9. **Code Quality**: Clean code, documentation, and best practices
10. **Modern Go**: Latest Go features and community standards

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

**Perfect for**: Entry-level to mid-level Golang developers looking to understand production-grade backend development, microservices architecture, and modern Go practices.