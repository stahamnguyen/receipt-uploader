# Receipt Uploader Service

A high-performance Go-based REST API service for uploading, storing, and serving receipt images with on-demand resizing capabilities.

## Features

- ✅ **Image Upload**: Upload receipt images (JPEG, PNG, GIF) up to 10MB
- ✅ **On-Demand Resizing**: Resize images dynamically while maintaining aspect ratio
- ✅ **Smart Caching**: Automatically cache resized images for faster subsequent requests
- ✅ **User Authentication**: Token-based API key authentication
- ✅ **Rate Limiting**: Configurable rate limits for uploads and downloads
- ✅ **File-Based Storage**: Efficient file system storage with organized directory structure
- ✅ **Graceful Shutdown**: Proper resource cleanup and request completion
- ✅ **Comprehensive Logging**: Structured JSON logging with request tracing
- ✅ **Error Handling**: Detailed error responses with appropriate HTTP status codes

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Unix-like environment (macOS, Linux)

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd receipt-uploader

# Install dependencies
go mod download

# Build the application
make build

# Run the application
make run
```

The server will start on `http://localhost:8080` by default.

### Alternative: Run with Docker

```bash
# Build Docker image
make docker-build

# Run with Docker Compose
make docker-run
```

## API Documentation

### Authentication

All API endpoints (except `/health`) require authentication using an API key in the `Authorization` header:

```
Authorization: Bearer <your-api-key>
```

**Default API Keys** (created automatically on first run):
- User 1: `test-api-key-user1`
- User 2: `test-api-key-user2`

### Endpoints

#### Health Check
```http
GET /health
```

Returns service health status (no authentication required).

**Response:**
```json
{
  "status": "healthy"
}
```

#### Upload Receipt
```http
POST /api/receipts
Content-Type: multipart/form-data
Authorization: Bearer <api-key>
```

Upload a receipt image.

**Request:**
- `image` (file): The receipt image file (JPEG, PNG, or GIF)

**Response (201 Created):**
```json
{
  "receipt": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "user_id": "user-1",
    "original_filename": "receipt.jpg",
    "storage_path": "./data/receipts/user-1/550e8400-e29b-41d4-a716-446655440000/original.jpg",
    "upload_timestamp": "2025-10-05T10:30:00Z",
    "content_type": "image/jpeg",
    "original_width": 2000,
    "original_height": 1500,
    "file_size": 458342
  },
  "message": "Receipt uploaded successfully"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1" \
  -F "image=@receipt.jpg"
```

#### Get Receipt Metadata
```http
GET /api/receipts/{id}
Authorization: Bearer <api-key>
```

Retrieve metadata for a specific receipt.

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "user-1",
  "original_filename": "receipt.jpg",
  "upload_timestamp": "2025-10-05T10:30:00Z",
  "content_type": "image/jpeg",
  "original_width": 2000,
  "original_height": 1500,
  "file_size": 458342
}
```

**Example:**
```bash
curl http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer test-api-key-user1"
```

#### Download Receipt Image
```http
GET /api/receipts/{id}/image?width={width}&height={height}
Authorization: Bearer <api-key>
```

Download the receipt image, optionally resized.

**Query Parameters:**
- `width` (optional): Target width in pixels
- `height` (optional): Target height in pixels
- If both specified, image is scaled to fit within bounds while maintaining aspect ratio
- If only one specified, the other is calculated proportionally
- If neither specified, returns original image

**Response (200 OK):**
Returns the image file with appropriate `Content-Type` header.

**Examples:**
```bash
# Download original image
curl http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image \
  -H "Authorization: Bearer test-api-key-user1" \
  -o original.jpg

# Download resized to 800px width (height calculated proportionally)
curl "http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image?width=800" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o resized.jpg

# Download resized to fit within 800x600
curl "http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image?width=800&height=600" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o thumbnail.jpg
```

#### List User Receipts
```http
GET /api/receipts
Authorization: Bearer <api-key>
```

List all receipts for the authenticated user.

**Response (200 OK):**
```json
{
  "receipts": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "user_id": "user-1",
      "original_filename": "receipt1.jpg",
      "upload_timestamp": "2025-10-05T10:30:00Z",
      "content_type": "image/jpeg",
      "original_width": 2000,
      "original_height": 1500,
      "file_size": 458342
    }
  ],
  "total": 1
}
```

**Example:**
```bash
curl http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1"
```

#### Delete Receipt
```http
DELETE /api/receipts/{id}
Authorization: Bearer <api-key>
```

Delete a receipt and all associated files.

**Response (204 No Content)**

**Example:**
```bash
curl -X DELETE http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer test-api-key-user1"
```

### Error Responses

All errors return a JSON response with the following format:

```json
{
  "error": "Error message",
  "code": "ERROR_CODE"
}
```

**Common Error Codes:**
- `UNAUTHORIZED` (401): Invalid or missing API key
- `NOT_FOUND` (404): Receipt not found
- `INVALID_INPUT` (400): Invalid request parameters
- `INVALID_IMAGE` (400): Invalid or corrupted image file
- `IMAGE_TOO_LARGE` (400): Image exceeds 10MB limit
- `UNSUPPORTED_FORMAT` (400): Image format not supported
- `RATE_LIMIT_EXCEEDED` (429): Rate limit exceeded
- `INTERNAL_SERVER_ERROR` (500): Internal server error

## Configuration

Configuration can be provided via:
1. JSON configuration file (use `-config` flag)
2. Environment variables (override file settings)
3. Default values

### Configuration File

Create a `config.json` file (see `config.example.json`):

```json
{
  "server_port": "8080",
  "storage_base_path": "./data/receipts",
  "max_upload_size": 10485760,
  "jpeg_quality": 85,
  "log_level": "info",
  "users_file_path": "./data/users/users.json",
  "rate_limit": {
    "uploads_per_hour": 100,
    "downloads_per_hour": 1000
  }
}
```

Run with config file:
```bash
./bin/server -config config.json
```

### Environment Variables

- `PORT` - Server port (default: 8080)
- `STORAGE_BASE_PATH` - Base path for file storage (default: ./data/receipts)
- `MAX_UPLOAD_SIZE` - Maximum upload size in bytes (default: 10485760)
- `LOG_LEVEL` - Log level: debug, info, warn, error (default: info)
- `USERS_FILE_PATH` - Path to users file (default: ./data/users/users.json)

**Example:**
```bash
PORT=3000 LOG_LEVEL=debug ./bin/server
```

## Development

### Project Structure

```
receipt-uploader/
├── cmd/
│   └── server/          # Main application entry point
│       └── main.go
├── internal/
│   ├── config/          # Configuration management
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # Authentication, logging, rate limiting
│   ├── model/           # Data models and errors
│   ├── service/         # Business logic
│   └── storage/         # File system storage
├── pkg/
│   ├── imageutil/       # Image processing utilities
│   └── validator/       # Input validation
├── data/                # Runtime data directory
│   ├── receipts/        # Stored receipt images
│   └── users/           # User data
├── examples/            # Example scripts
├── testdata/            # Test data
├── Makefile            # Build and development commands
├── Dockerfile          # Docker container definition
└── docker-compose.yml  # Docker Compose configuration
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make coverage

# Run benchmarks
make bench
```

### Development Commands

```bash
make build      # Build the application
make run        # Run the application
make test       # Run tests
make clean      # Clean build artifacts
make lint       # Lint the code
```

## Performance Considerations

### Image Resizing Strategy

The service implements lazy resizing with caching:
1. Original images are stored without processing
2. On first request for a specific size, image is resized
3. Resized version is cached to disk for future requests
4. Subsequent requests for the same size are served from cache

This approach:
- Minimizes storage for rarely-requested sizes
- Optimizes performance for frequently-requested sizes
- Reduces initial upload time

### Rate Limiting

Default rate limits:
- **Uploads**: 100 per hour per user
- **Downloads**: 1000 per hour per user

Rate limiting uses an in-memory sliding window algorithm with automatic cleanup.

### Concurrent Processing

The service supports concurrent requests using Go's goroutines. File operations are protected by mutexes to ensure thread safety.

## Architecture

See [ARCHITECTURE.md](ARCHITECTURE.md) for detailed architecture documentation.

## Security

- **Authentication**: Token-based API key authentication
- **Authorization**: Users can only access their own receipts
- **Input Validation**: All inputs are validated before processing
- **File Type Validation**: Images are validated using magic numbers, not just extensions
- **Rate Limiting**: Protects against abuse
- **Graceful Shutdown**: Prevents data corruption during shutdown

## License

MIT License - see LICENSE file for details

## Support

For issues and questions, please open an issue on the GitHub repository.
