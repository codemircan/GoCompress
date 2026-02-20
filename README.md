# Image Compression Service

A production-ready REST API for image compression and conversion, built with Go.

## Features

- **Image Compression**: Reduces file size of JPEG, PNG, and WebP images.
- **Format Conversion**: Automatically converts all processed images to WebP format.
- **Image Resizing**: Supports optional resizing while maintaining aspect ratio.
- **Security**:
  - 10MB upload limit.
  - Dimension checks (max 8K) before decoding to prevent OOM attacks.
  - Content-type sniffing (don't rely on client headers).
  - Rate limiting (per IP).
  - Request timeouts.
- **Performance**: In-memory processing using buffers.
- **Observability**: Structured JSON logging and health check endpoint.

## Tech Stack

- **Go 1.23**
- **Gin Web Framework**
- **Imaging** (Resizing)
- **Chai2010 WebP** (WebP Encoding)

## Getting Started

### Prerequisites

- Go 1.23+
- GCC (required for WebP CGO bindings)

### Local Run

1. Clone the repository:
   ```bash
   git clone <repo-url>
   cd image-comp-service
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Run the server:
   ```bash
   go run cmd/server/main.go
   ```
   The server will start on `http://localhost:8080`.

### Using Docker

The project includes a multi-stage Dockerfile for a minimal production image.

1. Build and run with Docker Compose:
   ```bash
   docker-compose up --build
   ```

## API Usage

### 1. Compress Image

**Endpoint**: `POST /compress`

**Request**: `multipart/form-data`
- `image`: The image file (JPEG, PNG, WebP, max 10MB).

**Query Parameters**:
- `quality`: (Optional) Compression quality 1-100 (default: 75).
- `width`: (Optional) Target width in pixels.
- `height`: (Optional) Target height in pixels.

*Note: If only one of `width` or `height` is provided, the other will be calculated automatically to preserve the aspect ratio.*

**Example using `curl`**:

```bash
curl -X POST -F "image=@photo.jpg" \
     "http://localhost:8080/compress?quality=80&width=800" \
     --output compressed.webp
```

### 2. Health Check

**Endpoint**: `GET /health`

**Example**:
```bash
curl http://localhost:8080/health
```

## Running Tests

```bash
go test ./internal/...
```

## Architecture

The project follows clean architecture principles:
- `/cmd/server`: Application entry point and server configuration.
- `/internal/handler`: HTTP request handling and middleware.
- `/internal/service`: Core business logic (image processing).
- `/internal/utils`: Validation, parsing, and helper functions.
