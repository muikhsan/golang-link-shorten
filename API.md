# URL Shortener API Documentation

## Base URLs
- **API Server**: `http://localhost:8888`
- **Web Interface**: `http://localhost:3000`

## API Endpoints

### Health Check
Check if the API service is running.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "status": "ok",
  "service": "url-shortener"
}
```

---

### Create Short URL
Create a new shortened URL.

**Endpoint:** `POST /shorten`

**Request Body:**
```json
{
  "url": "https://www.example.com/some/very/long/url/that/needs/shortening"
}
```

**Success Response (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "url": "https://www.example.com/some/very/long/url/that/needs/shortening",
  "shortCode": "aBc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z"
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "invalid URL format"
}
```

**Usage Example:**
```bash
curl -X POST http://localhost:8888/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/very/long/url"}'
```

---

### Retrieve Original URL
Get the original URL from a short code.

**Endpoint:** `GET /shorten/{shortCode}`

**Success Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "url": "https://www.example.com/some/very/long/url/that/needs/shortening",
  "shortCode": "aBc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z"
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "URL not found"
}
```

**Usage Example:**
```bash
curl http://localhost:8888/shorten/aBc123
```

---

### Update Short URL
Update the target URL of an existing short code.

**Endpoint:** `PUT /shorten/{shortCode}`

**Request Body:**
```json
{
  "url": "https://www.example.com/updated/url"
}
```

**Success Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "url": "https://www.example.com/updated/url",
  "shortCode": "aBc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:30:00Z"
}
```

**Error Responses:**
- `400 Bad Request` - Invalid URL format
- `404 Not Found` - Short code not found

**Usage Example:**
```bash
curl -X PUT http://localhost:8888/shorten/aBc123 \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com/new/url"}'
```

---

### Delete Short URL
Delete an existing short URL.

**Endpoint:** `DELETE /shorten/{shortCode}`

**Success Response:** `204 No Content`

**Error Response (404 Not Found):**
```json
{
  "error": "URL not found"
}
```

**Usage Example:**
```bash
curl -X DELETE http://localhost:8888/shorten/aBc123
```

---

### Get URL Statistics
Get access statistics for a short URL.

**Endpoint:** `GET /shorten/{shortCode}/stats`

**Success Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "url": "https://www.example.com/some/very/long/url/that/needs/shortening",
  "shortCode": "aBc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z",
  "accessCount": 42
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "URL not found"
}
```

**Usage Example:**
```bash
curl http://localhost:8888/shorten/aBc123/stats
```

---

## Frontend Web Interface

### Home Page
**URL:** `http://localhost:3000`

The web interface provides a user-friendly way to:
- Shorten URLs using a simple form
- Manage existing URLs by entering short codes
- View statistics and access counts
- Update or delete URLs
- Automatic URL validation and error handling

### URL Redirection
**URL:** `http://localhost:3000/{shortCode}`

When accessing a short URL through the web interface, users are automatically redirected to the original URL. The access count is incremented for statistics tracking.

---

## Error Handling

All API endpoints return appropriate HTTP status codes:

- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `204 No Content` - Resource deleted successfully
- `400 Bad Request` - Invalid request (malformed JSON, invalid URL)
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

Error responses include descriptive error messages:

```json
{
  "error": "Description of what went wrong",
  "message": "Additional details (optional)"
}
```

---

## Features

### URL Validation
- Validates URL format before shortening
- Ensures URLs have proper scheme (http/https) and host
- Rejects malformed or incomplete URLs

### Short Code Generation
- Generates 6-character random short codes
- Uses cryptographically secure random generation
- Ensures uniqueness through database constraints
- Automatic retry mechanism for collision handling

### Statistics Tracking
- Tracks access count for each short URL
- Provides detailed access statistics
- Increments counter on each redirect

### Database Design
- MongoDB with optimized indexes
- Unique constraints on short codes
- Efficient queries for high performance
- Automatic database connection management

---

## Development & Testing

### Running Tests
```bash
go test -v ./...
```

### Building the Application
```bash
make build
```

This creates an optimized binary at `build/url-shortener`.

### Starting with Docker
```bash
docker-compose up -d
```

### Health Check
```bash
curl http://localhost:8888/health
```

---

## Configuration

The application can be configured via multiple methods:

### 1. YAML Configuration File
`etc/shortener-api.yaml`:
```yaml
Name: shortener-api
Host: 0.0.0.0
Port: 8888

Mongo:
  URL: mongodb://localhost:27017
  Database: url_shortener

Web:
  Port: 3000
```

### 2. Environment Variables (Recommended)

Create a `.env` file or set system environment variables:

```bash
# Database Configuration
MONGO_URL=mongodb://localhost:27017
MONGO_DATABASE=url_shortener

# Server Configuration
API_HOST=0.0.0.0
API_PORT=8888
WEB_PORT=3000

# Application Configuration
ENV=development
LOG_LEVEL=info
DEBUG=false
```

### 3. Environment Variables Override

Environment variables take precedence over YAML configuration:
- `MONGO_URL` - MongoDB connection string
- `MONGO_DATABASE` - Database name
- `API_HOST` - API server host
- `API_PORT` - API server port
- `WEB_PORT` - Web server port
- `ENV` - Environment mode (development/production)
- `LOG_LEVEL` - Logging level (debug/info/warn/error)
- `DEBUG` - Enable debug mode (true/false)

For complete configuration guide, see [ENVIRONMENT.md](ENVIRONMENT.md).

### Configuration Examples

**Development:**
```bash
MONGO_URL=mongodb://localhost:27017
MONGO_DATABASE=url_shortener_dev
ENV=development
DEBUG=true
```

**Production:**
```bash
MONGO_URL=mongodb+srv://user:pass@cluster.mongodb.net
MONGO_DATABASE=url_shortener_prod
ENV=production
DEBUG=false
```
