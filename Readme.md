# Hybrid Go Framework

A production-ready hybrid framework built with Go that combines REST APIs and GraphQL, featuring PostgreSQL/SQLite databases, Redis caching, comprehensive testing, and modern development practices.

## 🚀 Features

* **Hybrid API Approach**: REST endpoints and GraphQL queries in the same application
* **Database Flexibility**: PostgreSQL for production, SQLite for testing
* **Mixed Query Strategy**: GORM for simple operations, raw SQL for complex queries
* **Redis Caching**: Intelligent caching layer for improved performance
* **Comprehensive Testing**: Unit tests, integration tests, and test coverage
* **Production Ready**: Docker support, health checks, logging, and monitoring
* **Developer Friendly**: Hot reload, Swagger docs, proper project structure

## 🛠 Tech Stack

* **Language**: Go 1.21+
* **Web Framework**: Gin
* **GraphQL**: gqlgen
* **Database**: PostgreSQL (production), SQLite (testing)
* **ORM**: GORM + Raw SQL queries
* **Cache**: Redis
* **Documentation**: Swagger/OpenAPI
* **Testing**: testify, gomock
* **Containerization**: Docker & Docker Compose

## 📁 Project Structure

```
hybrid-go-framework/
├── cmd/server/           # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connections and migrations
│   ├── models/          # Data models and DTOs
│   ├── repositories/    # Data access layer (hybrid ORM/SQL)
│   ├── services/        # Business logic layer
│   ├── controllers/     # HTTP request handlers
│   ├── graphql/         # GraphQL schema and resolvers
│   ├── validators/      # Input validation logic
│   ├── middleware/      # HTTP middleware
│   └── cache/           # Redis client and caching logic
├── pkg/                 # Shared packages
├── test/               # Test utilities and fixtures
├── docs/               # API documentation
├── docker/             # Docker configuration
└── scripts/            # Build and deployment scripts
```

## 🚀 Quick Start

### Prerequisites

* Go 1.21+
* PostgreSQL 13+
* Redis 6+
* Docker & Docker Compose (optional)

### Setup

1. **Clone the repository**

```bash
git clone <repository-url>
cd hybrid-go-framework
```

2. **Install dependencies**

```bash
make deps
```

3. **Setup environment**

```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run with Docker (Recommended)**

```bash
make docker-run
```

Or run locally:

5. **Setup database**

```bash
make migrate
make seed
```

6. **Start the application**

```bash
make run
# or for development with hot reload
make dev
```

## 📚 API Documentation

### REST API

* Base URL: `http://localhost:8080/api/v1`
* Swagger UI: `http://localhost:8080/swagger/index.html`

#### Endpoints

* `GET /api/v1/users` - List users with pagination and filtering
* `POST /api/v1/users` - Create a new user
* `GET /api/v1/users/:id` - Get user by ID
* `PUT /api/v1/users/:id` - Update user
* `DELETE /api/v1/users/:id` - Delete user (soft delete)

### GraphQL API

* Endpoint: `http://localhost:8080/graphql`
* Playground: `http://localhost:8080/graphql` (development only)

#### Example Queries

**Get all users:**

```graphql
query {
  users(filters: { page: 1, limit: 10 }) {
    users {
      id
      name
      email
      age
      active
      createdAt
    }
    total
    totalPages
  }
}
```

**Create user:**

```graphql
mutation {
  createUser(input: {
    name: "John Doe"
    email: "john@example.com"
    age: 30
    active: true
  }) {
    id
    name
    email
    age
    active
    createdAt
    updatedAt
  }
}
```

**Update user:**

```graphql
mutation {
  updateUser(id: "1", input: {
    name: "Jane Doe"
    email: "jane@example.com"
    age: 32
    active: true
  }) {
    id
    name
    email
    age
    active
    updatedAt
  }
}
```

**Get user by ID:**

```graphql
query {
  user(id: "1") {
    id
    name
    email
    age
    active
    createdAt
    updatedAt
  }
}
```

## 🧪 Testing

The framework includes comprehensive testing coverage for all layers:

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run integration tests
make test-integration

# Run specific test file
go test -v ./internal/services/

# Run tests with race detection
make test-race
```

### Test Types

* **Unit Tests**: Test individual functions and methods in isolation
* **Integration Tests**: Test complete workflows and database interactions
* **API Tests**: Test HTTP endpoints and GraphQL resolvers
* **Repository Tests**: Test data access layer with test database

### Test Structure

```
test/
├── fixtures/           # Test data fixtures
├── mocks/             # Mock implementations
├── testutils/         # Test utilities and helpers
└── integration/       # Integration test suites
```

## 🏗 Architecture

### Layered Architecture

The framework follows a clean architecture pattern with clear separation of concerns:

1. **Controllers/GraphQL Resolvers**: Handle HTTP requests and GraphQL queries
2. **Services**: Contain business logic
3. **Repositories**: Handle data access (GORM + raw SQL)
4. **Models**: Define data structures and validation rules
5. **Cache**: Redis-based caching layer

### Database Strategy

**Hybrid Query Approach:**
- Use GORM for simple CRUD operations
- Use raw SQL for complex queries and performance-critical operations
- Automatic query caching with Redis

**Example Repository Pattern:**

```go
type UserRepository interface {
    GetByID(ctx context.Context, id uint) (*models.User, error)
    Create(ctx context.Context, user *models.User) error
    GetUserStats(ctx context.Context) (*models.UserStats, error) // Raw SQL
}
```

### Caching Strategy

Intelligent caching with multiple levels:
- **Query Result Caching**: Cache database query results
- **Object Caching**: Cache frequently accessed objects
- **API Response Caching**: Cache HTTP responses for read-heavy endpoints

## 🔧 Configuration

The application uses environment-based configuration with sensible defaults:

### Environment Variables

```env
# Server Configuration
PORT=8080
GIN_MODE=release
CORS_ORIGINS=*

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_NAME=hybrid_go_framework
DB_USER=postgres
DB_PASSWORD=password
DB_SSL_MODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=25
DB_CONN_MAX_LIFETIME=300s

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_MAX_RETRIES=3

# Logging Configuration
LOG_LEVEL=info
LOG_FORMAT=json

# JWT Configuration (if authentication is enabled)
JWT_SECRET=your-secret-key
JWT_EXPIRY=24h

# Cache Configuration
CACHE_DEFAULT_EXPIRY=3600
CACHE_MAX_MEMORY=256mb
```

## 🐳 Docker Support

### Development with Docker Compose

```bash
# Start all services (app, postgres, redis)
make docker-run

# Stop all services
make docker-stop

# View logs
make docker-logs

# Rebuild and restart
make docker-rebuild
```

### Production Docker

```dockerfile
# Multi-stage build for minimal production image
FROM golang:1.21-alpine AS builder
# ... build stage

FROM alpine:latest AS production
# ... production stage with minimal dependencies
```

## 📊 Monitoring and Health Checks

### Health Check Endpoints

* `GET /health` - Basic health check
* `GET /health/ready` - Readiness probe (checks database and Redis connectivity)
* `GET /health/live` - Liveness probe

### Metrics

The framework includes built-in metrics collection:
- Request duration and count
- Database query performance
- Cache hit/miss ratios
- Error rates

## 🚀 Deployment

### Production Deployment

1. **Environment Setup**
```bash
# Set production environment variables
export GIN_MODE=release
export DB_HOST=your-postgres-host
export REDIS_HOST=your-redis-host
```

2. **Database Migration**
```bash
make migrate-prod
```

3. **Build and Deploy**
```bash
make build
./bin/server
```

### Docker Deployment

```bash
# Build production image
make docker-build-prod

# Deploy with docker-compose
docker-compose -f docker-compose.prod.yml up -d
```

### Kubernetes Deployment

Kubernetes manifests are available in the `k8s/` directory:

```bash
kubectl apply -f k8s/
```

## 🛠 Development

### Hot Reload

For development, the framework supports hot reload:

```bash
make dev
# or
air
```

### Code Generation

Generate GraphQL code and mocks:

```bash
# Generate GraphQL resolvers
make generate-graphql

# Generate mocks
make generate-mocks

# Generate Swagger docs
make generate-swagger
```

### Database Migrations

```bash
# Create new migration
make migration-create name=add_user_table

# Run migrations
make migrate

# Rollback migration
make migrate-down

# Migration status
make migrate-status
```


### Update if it's ask any CGI_ENABLED issue
```bash
export CGO_ENABLED=1
```


## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Make your changes and add tests
4. Run the test suite: `make test`
5. Commit your changes: `git commit -m 'Add amazing feature'`
6. Push to the branch: `git push origin feature/amazing-feature`
7. Open a Pull Request

### Code Standards

- Follow Go conventions and use `gofmt`
- Write tests for new features
- Update documentation as needed
- Ensure all tests pass before submitting PR

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM](https://gorm.io/)
- [gqlgen](https://gqlgen.com/)
- [Testify](https://github.com/stretchr/testify)
- [Docker](https://www.docker.com/)

## 📞 Support

If you have any questions or run into issues, please:

1. Check the [documentation](docs/)
2. Search existing [issues](https://github.com/your-org/hybrid-go-framework/issues)
3. Create a new issue if needed

---

**Happy coding! 🚀**