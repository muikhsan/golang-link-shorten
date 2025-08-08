# Environment Variables Configuration Guide

This document explains how to use environment variables to configure the URL Shortener Service.

## Overview

The URL Shortener Service supports configuration through:
1. **YAML configuration file** (`etc/shortener-api.yaml`) - Default values
2. **Environment variables** - Override defaults
3. **.env file** - Load environment variables from file

Environment variables take precedence over YAML configuration, allowing you to easily override settings for different environments (development, staging, production) without changing code.

## Environment Variables

### Database Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `MONGO_URL` | MongoDB connection string | `mongodb://localhost:27017` | `mongodb://user:pass@host:port/db` |
| `MONGO_DATABASE` | MongoDB database name | `url_shortener` | `my_url_db` |

#### MongoDB URL Examples:
```bash
# Local MongoDB (no authentication)
MONGO_URL=mongodb://localhost:27017

# MongoDB with authentication
MONGO_URL=mongodb://username:password@localhost:27017

# MongoDB Atlas (cloud)
MONGO_URL=mongodb+srv://username:password@cluster.mongodb.net

# MongoDB with additional options
MONGO_URL=mongodb://localhost:27017/mydb?authSource=admin&ssl=true
```

### API Server Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `API_HOST` | API server bind address | `0.0.0.0` | `localhost`, `127.0.0.1` |
| `API_PORT` | API server port | `8888` | `8080`, `3001` |

### Web Server Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `WEB_PORT` | Web frontend port | `3000` | `8080`, `5000` |

### Application Configuration

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `ENV` | Environment mode | `development` | `production`, `staging` |
| `LOG_LEVEL` | Logging level | `info` | `debug`, `warn`, `error` |
| `DEBUG` | Enable debug mode | `false` | `true`, `false` |

## Usage Examples

### 1. Using .env File (Recommended for Development)

Create a `.env` file in the project root:

```bash
# .env
MONGO_URL=mongodb://localhost:27017
MONGO_DATABASE=url_shortener_dev
API_PORT=9000
WEB_PORT=3001
ENV=development
DEBUG=true
```

Then run the application:
```bash
./url-shortener
```

### 2. Using System Environment Variables

```bash
# Set environment variables
export MONGO_URL="mongodb://localhost:27017"
export MONGO_DATABASE="url_shortener_prod"
export API_PORT=8888
export WEB_PORT=3000
export ENV=production
export DEBUG=false

# Run the application
./url-shortener
```

### 3. Inline Environment Variables

```bash
MONGO_URL=mongodb://localhost:27017 \
MONGO_DATABASE=url_shortener_test \
API_PORT=8889 \
WEB_PORT=3001 \
./url-shortener
```

### 4. Docker Environment Variables

#### Using docker-compose with .env file:
```bash
# Your .env file is automatically loaded
docker-compose up -d
```

#### Override specific variables:
```bash
MONGO_DATABASE=production_db docker-compose up -d
```

#### Using Docker run:
```bash
docker run -e MONGO_URL=mongodb://host:27017 \
           -e MONGO_DATABASE=my_db \
           -e API_PORT=8888 \
           -p 8888:8888 \
           url-shortener
```

## Environment-Specific Configurations

### Development Environment
```bash
# .env.development
MONGO_URL=mongodb://localhost:27017
MONGO_DATABASE=url_shortener_dev
API_HOST=localhost
API_PORT=8888
WEB_PORT=3000
ENV=development
LOG_LEVEL=debug
DEBUG=true
```

### Staging Environment
```bash
# .env.staging
MONGO_URL=mongodb://staging-db:27017
MONGO_DATABASE=url_shortener_staging
API_HOST=0.0.0.0
API_PORT=8888
WEB_PORT=3000
ENV=staging
LOG_LEVEL=info
DEBUG=false
```

### Production Environment
```bash
# .env.production
MONGO_URL=mongodb+srv://prod-user:secure-password@cluster.mongodb.net
MONGO_DATABASE=url_shortener_prod
API_HOST=0.0.0.0
API_PORT=8888
WEB_PORT=3000
ENV=production
LOG_LEVEL=warn
DEBUG=false
```

## Configuration Priority

The application loads configuration in this order (later values override earlier ones):

1. **Default values** (hardcoded in the application)
2. **YAML configuration file** (`etc/shortener-api.yaml`)
3. **Environment variables** from system
4. **Environment variables** from `.env` file

## Validation

The application validates configuration on startup:

- MongoDB URL and database name are required
- Port numbers must be between 1 and 65535
- Invalid values will cause startup to fail with descriptive error messages

## Security Best Practices

### 1. Keep Sensitive Data in Environment Variables

❌ **Don't** put sensitive data in configuration files:
```yaml
# BAD - Don't do this
Mongo:
  URL: mongodb://user:password123@host:27017
```

✅ **Do** use environment variables:
```bash
# GOOD - Use environment variables
MONGO_URL=mongodb://user:password123@host:27017
```

### 2. Use Different .env Files for Different Environments

```bash
# Development
.env.development

# Staging
.env.staging

# Production (or use system environment variables)
.env.production
```

### 3. Add .env to .gitignore

Ensure your `.env` files are not committed to version control:

```bash
# .gitignore
.env
.env.local
.env.*.local
```

## Troubleshooting

### Common Issues

1. **Application won't start - "MongoDB URL is required"**
   - Ensure `MONGO_URL` is set in your environment or .env file

2. **Port already in use**
   - Change `API_PORT` or `WEB_PORT` to available ports
   - Check what's using the port: `lsof -i :8888`

3. **Can't connect to MongoDB**
   - Verify MongoDB is running: `mongo --eval "db.stats()"`
   - Check the connection string format
   - Verify network connectivity

### Debug Configuration

Use the environment checker to see current configuration:

```bash
make env-check
```

Or add debug logging to see what configuration is being loaded:

```bash
DEBUG=true ./url-shortener
```

## Examples for Different Scenarios

### Local Development with Docker MongoDB

```bash
# .env
MONGO_URL=mongodb://localhost:27017
MONGO_DATABASE=url_shortener_dev
API_PORT=8888
WEB_PORT=3000
ENV=development
DEBUG=true
```

```bash
# Start MongoDB with Docker
docker run -d -p 27017:27017 --name mongo mongo:7.0

# Run the application
./url-shortener
```

### Cloud Deployment (MongoDB Atlas)

```bash
# .env.production
MONGO_URL=mongodb+srv://myuser:mypassword@cluster0.abcde.mongodb.net/url_shortener?retryWrites=true&w=majority
MONGO_DATABASE=url_shortener
API_HOST=0.0.0.0
API_PORT=8888
WEB_PORT=3000
ENV=production
LOG_LEVEL=info
DEBUG=false
```

### Multiple Instances (Load Balancing)

```bash
# Instance 1
API_PORT=8888
WEB_PORT=3000

# Instance 2
API_PORT=8889
WEB_PORT=3001

# Instance 3
API_PORT=8890
WEB_PORT=3002
```

This guide should help you configure the URL Shortener Service for any environment or deployment scenario.
