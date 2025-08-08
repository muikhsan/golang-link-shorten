# Build System Guide

This document explains the build system for the URL Shortener Service.

## Build Directory Structure

The project uses a dedicated `build/` directory to organize all compiled binaries and keep the project root clean.

```
golang-link-shorten/
├── build/                     # Build output directory
│   ├── url-shortener         # Default build
│   ├── url-shortener-linux-amd64
│   ├── url-shortener-linux-arm64
│   ├── url-shortener-darwin-amd64
│   ├── url-shortener-darwin-arm64
│   └── url-shortener-windows-amd64.exe
├── main.go                   # Application entry point
└── ...
```

## Build Commands

### Standard Build
```bash
make build
```
- Creates optimized binary at `build/url-shortener`
- Suitable for local development and testing
- Uses current OS and architecture

### Release Build
```bash
make build-release
```
- Creates optimized binary with reduced size (`-ldflags="-s -w"`)
- Strips debug information and symbol tables
- Recommended for production deployments

### Cross-Platform Build
```bash
make build-all
```
- Builds for multiple operating systems and architectures:
  - Linux (amd64, arm64)
  - macOS (amd64, arm64) 
  - Windows (amd64)
- Useful for creating distribution packages

### Clean Build Artifacts
```bash
make clean
```
- Removes all files from `build/` directory
- Cleans other build artifacts (coverage files, logs)
- Removes any binaries in the root directory

## Build Flags and Optimization

### Standard Build
```bash
go build -o build/url-shortener main.go
```

### Release Build (Optimized)
```bash
go build -ldflags="-s -w" -o build/url-shortener main.go
```

**Optimization flags:**
- `-s`: Omit symbol table and debug info
- `-w`: Omit DWARF symbol table
- Results in smaller binary size (typically 20-30% reduction)

### Cross-Platform Build
```bash
GOOS=linux GOARCH=amd64 go build -o build/url-shortener-linux-amd64 main.go
```

**Supported platforms:**
- `linux/amd64` - Standard Linux 64-bit
- `linux/arm64` - Linux ARM 64-bit (Raspberry Pi, AWS Graviton)
- `darwin/amd64` - macOS Intel
- `darwin/arm64` - macOS Apple Silicon (M1/M2)
- `windows/amd64` - Windows 64-bit

## Docker Build

The Dockerfile also uses the build directory pattern:

```dockerfile
# Build stage
RUN mkdir -p build && CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o build/url-shortener .

# Runtime stage
COPY --from=builder /app/build/url-shortener .
CMD ["./url-shortener"]
```

## Running Built Binaries

### Local Development
```bash
make run                    # Build and run
./build/url-shortener      # Run existing binary
```

### Production Deployment
```bash
# Copy appropriate binary to production server
scp build/url-shortener-linux-amd64 user@server:/opt/url-shortener/
ssh user@server '/opt/url-shortener/url-shortener-linux-amd64'
```

### Different Platforms
```bash
# Linux
./build/url-shortener-linux-amd64

# macOS Intel
./build/url-shortener-darwin-amd64

# macOS Apple Silicon
./build/url-shortener-darwin-arm64

# Windows
./build/url-shortener-windows-amd64.exe
```

## Build Configuration

### Environment Variables for Build
```bash
# Override default build output
GOOS=linux GOARCH=arm64 make build

# Build with specific Go version
GO_VERSION=1.21 make build
```

### Build Information Embedding
You can embed build information into the binary:

```bash
go build -ldflags="-X main.version=1.0.0 -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o build/url-shortener main.go
```

## Performance Considerations

### Binary Size Comparison
| Build Type | Typical Size | Use Case |
|------------|-------------|----------|
| Standard | ~15-20 MB | Development, debugging |
| Release (`-s -w`) | ~12-15 MB | Production deployment |
| CGO_ENABLED=0 | ~10-12 MB | Container deployment |

### Build Time Optimization
```bash
# Parallel builds for cross-platform
make build-all -j4

# Use build cache
export GOCACHE=/tmp/go-build-cache
make build
```

## Continuous Integration

### GitHub Actions Example
```yaml
- name: Build application
  run: make build-all

- name: Upload release binaries
  uses: actions/upload-artifact@v3
  with:
    name: url-shortener-binaries
    path: build/
```

### Docker Multi-Stage Build
The project's Dockerfile uses multi-stage builds for optimal image size:

1. **Builder stage**: Compiles the Go application
2. **Runtime stage**: Creates minimal Alpine Linux image with just the binary

## Troubleshooting

### Common Build Issues

1. **CGO Dependencies**
   ```bash
   # Disable CGO for static linking
   CGO_ENABLED=0 go build -o build/url-shortener main.go
   ```

2. **Module Cache Issues**
   ```bash
   go clean -modcache
   go mod download
   make build
   ```

3. **Cross-Compilation Issues**
   ```bash
   # Install specific toolchain
   go install golang.org/x/tools/cmd/goimports@latest
   make build-all
   ```

### Build Verification
```bash
# Check binary information
file build/url-shortener
ldd build/url-shortener  # Linux dependencies
otool -L build/url-shortener  # macOS dependencies

# Test binary
./build/url-shortener --version
```

This build system provides flexibility for development, testing, and deployment across different environments while maintaining a clean project structure.
