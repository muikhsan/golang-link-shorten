# URL Shortener Service

A comprehensive URL shortening service built with Go, featuring a REST API using go-zero framework, MongoDB for data persistence, and a beautiful Fiber-based web frontend.

## Features

- ✅ **RESTful API** - Complete CRUD operations for URL management
- ✅ **URL Shortening** - Generate unique short codes for long URLs
- ✅ **Statistics Tracking** - Track access counts for each shortened URL
- ✅ **Web Interface** - Beautiful, responsive frontend built with Fiber
- ✅ **URL Redirection** - Automatic redirection from short URLs to original URLs
- ✅ **MongoDB Integration** - Persistent storage with indexing
- ✅ **Validation** - URL validation and error handling
- ✅ **CORS Support** - Cross-origin resource sharing enabled

## Tech Stack

- **Backend Framework**: [go-zero](https://github.com/zeromicro/go-zero) - Microservice framework
- **Web Frontend**: [Fiber](https://github.com/gofiber/fiber) - Express-inspired web framework
- **Database**: [MongoDB](https://www.mongodb.com/) - NoSQL document database
- **Language**: Go 1.21+

## API Endpoints

### Create Short URL
```http
POST /shorten
Content-Type: application/json

{
  "url": "https://www.example.com/some/long/url"
}
```

**Response (201 Created):**
```json
{
  "id": "1",
  "url": "https://www.example.com/some/long/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z"
}
```

### Retrieve Original URL
```http
GET /shorten/{shortCode}
```

**Response (200 OK):**
```json
{
  "id": "1",
  "url": "https://www.example.com/some/long/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z"
}
```

### Update Short URL
```http
PUT /shorten/{shortCode}
Content-Type: application/json

{
  "url": "https://www.example.com/some/updated/url"
}
```

### Delete Short URL
```http
DELETE /shorten/{shortCode}
```

**Response:** `204 No Content`

### Get URL Statistics
```http
GET /shorten/{shortCode}/stats
```

**Response (200 OK):**
```json
{
  "id": "1",
  "url": "https://www.example.com/some/long/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z",
  "accessCount": 10
}
```

## Prerequisites

- **Go 1.21+**
- **MongoDB** (local or cloud instance)
- **Git**

## Installation & Setup

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd golang-link-shorten
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Setup environment configuration**
   ```bash
   make setup
   ```
   This will create a `.env` file from `.env.example`. Edit the `.env` file to match your environment:
   ```bash
   # Edit configuration
   nano .env
   ```

4. **Set up MongoDB**
   
   **Option A: Local MongoDB**
   ```bash
   # Install MongoDB locally, or use Docker:
   make mongo-start
   ```
   
   **Option B: MongoDB Atlas (Cloud)**
   - Create a MongoDB Atlas account
   - Create a cluster and get the connection string
   - Update `MONGO_URL` in your `.env` file

5. **Run the application**
   ```bash
   make run
   ```
   
   Or build and run manually:
   ```bash
   make build
   ./build/url-shortener
   ```
   
   Or use the convenience script:
   ```bash
   ./run.sh
   ```

   The application will start two servers:
   - **API Server**: `http://localhost:8888`
   - **Web Frontend**: `http://localhost:3000`

### Quick Start with Docker

```bash
# Start everything with Docker Compose
make docker-up

# Or manually:
docker-compose up -d
```

## Configuration

The application supports flexible configuration through:

1. **YAML configuration file**: `etc/shortener-api.yaml` (default values)
2. **Environment variables**: Override any configuration
3. **.env file**: Load environment variables from file (recommended for development)

### Environment Variables

Key environment variables you can configure:

| Variable | Description | Default |
|----------|-------------|---------|
| `MONGO_URL` | MongoDB connection string | `mongodb://localhost:27017` |
| `MONGO_DATABASE` | Database name | `url_shortener` |
| `API_HOST` | API server host | `0.0.0.0` |
| `API_PORT` | API server port | `8888` |
| `WEB_PORT` | Web server port | `3000` |
| `ENV` | Environment (development/production) | `development` |
| `DEBUG` | Enable debug mode | `false` |

See [ENVIRONMENT.md](ENVIRONMENT.md) for complete configuration guide.

### Example .env file

```bash
# Database
MONGO_URL=mongodb://localhost:27017
MONGO_DATABASE=url_shortener_dev

# Server Configuration  
API_PORT=8888
WEB_PORT=3000

# Application
ENV=development
DEBUG=true
```

## Usage

### Using the Web Interface

1. Open your browser and navigate to `http://localhost:3000`
2. Use the form to shorten URLs
3. Manage existing URLs using the short codes
4. View statistics and update/delete URLs

### Using the API

#### Create a short URL:
```bash
curl -X POST http://localhost:8888/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/very/long/url"}'
```

#### Access a short URL (redirects):
```bash
curl -L http://localhost:3000/abc123
```

#### Get URL info:
```bash
curl http://localhost:8888/shorten/abc123
```

#### Get statistics:
```bash
curl http://localhost:8888/shorten/abc123/stats
```

## Project Structure

```
golang-link-shorten/
├── main.go                    # Application entry point
├── go.mod                     # Go module file
├── etc/
│   └── shortener-api.yaml     # Configuration file
├── internal/
│   ├── config/
│   │   └── config.go          # Configuration structures
│   ├── handler/
│   │   ├── url_handler.go     # HTTP handlers
│   │   └── routes.go          # Route definitions
│   ├── repository/
│   │   └── mongo.go           # MongoDB repository implementation
│   ├── service/
│   │   └── url_service.go     # Business logic
│   └── types/
│       └── types.go           # Data structures and DTOs
└── web/
    ├── server.go              # Fiber web server
    └── static/
        ├── index.html         # Main web interface
        └── 404.html           # 404 error page
```

## Key Features

### URL Validation
- Validates URL format before shortening
- Ensures URLs have proper scheme and host

### Unique Short Code Generation
- Generates cryptographically random short codes
- Ensures uniqueness through database constraints
- Retry mechanism for collision handling

### Access Tracking
- Tracks number of times each short URL is accessed
- Provides statistics through API endpoints

### Error Handling
- Comprehensive error responses
- Graceful handling of invalid requests
- User-friendly error messages

### Database Design
- MongoDB with proper indexing
- Unique constraints on short codes
- Optimized queries for performance

## Development

### Running Tests
```bash
go test -v ./...
```

### Building the Application

The project uses a `build/` directory to keep binaries organized:

```bash
# Standard build (creates build/url-shortener)
make build

# Release build (optimized with smaller binary size)
make build-release

# Cross-platform builds (Linux, macOS, Windows)
make build-all

# Clean all build artifacts
make clean
```

All binaries are created in the `build/` directory to keep the project root clean.

### Building for Production
```bash
# Optimized build
make build-release
./build/url-shortener
```

### Environment Variables

You can override configuration using environment variables:
- `MONGO_URL`: MongoDB connection string
- `MONGO_DATABASE`: Database name
- `API_PORT`: API server port
- `WEB_PORT`: Web server port

## Docker Support

Create a `Dockerfile` for containerization:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/etc ./etc
COPY --from=builder /app/web ./web
CMD ["./main"]
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Troubleshooting

### Common Issues

1. **MongoDB Connection Issues**
   - Ensure MongoDB is running
   - Check connection string in configuration
   - Verify database permissions

2. **Port Already in Use**
   - Change ports in `etc/shortener-api.yaml`
   - Kill processes using the ports

3. **Dependencies Issues**
   - Run `go mod tidy` to resolve dependencies
   - Ensure Go version compatibility

## Troubleshooting

### Common Issues

1. **MongoDB Connection Issues**
   ```bash
   # Check if MongoDB is running
   make mongo-start
   
   # Or check your connection string
   make env-check
   ```

2. **Port Already in Use**
   ```bash
   # Change ports in .env file
   API_PORT=9000
   WEB_PORT=3001
   ```

3. **Dependencies Issues**
   ```bash
   # Clean and reinstall dependencies
   go clean -modcache
   go mod tidy
   ```

4. **Environment Configuration**
   ```bash
   # Check current environment configuration
   make env-check
   
   # Reset environment file
   make env-example
   ```

### Logs and Debugging

Enable debug mode in your `.env` file:
```bash
DEBUG=true
LOG_LEVEL=debug
```

### Support

For support and questions, please:
1. Check the [Environment Configuration Guide](ENVIRONMENT.md)
2. Review the [API Documentation](API.md)
3. Open an issue on the GitHub repository

### Roadmap.sh
https://roadmap.sh/projects/url-shortening-service