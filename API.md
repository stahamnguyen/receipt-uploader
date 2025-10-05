# API Specification

## Overview

The Receipt Uploader API provides RESTful endpoints for managing receipt images with authentication, rate limiting, and on-demand image resizing.

**Base URL**: `http://localhost:8080`

**Authentication**: All endpoints (except `/health`) require Bearer token authentication.

## Authentication

Include your API key in the `Authorization` header:

```
Authorization: Bearer <api-key>
```

### Default Test Users

| User ID | API Key | Email |
|---------|---------|-------|
| user-1  | test-api-key-user1 | user1@example.com |
| user-2  | test-api-key-user2 | user2@example.com |

## Rate Limits

- **Uploads**: 100 requests per hour per user
- **Downloads**: 1000 requests per hour per user

When rate limit is exceeded, API returns `429 Too Many Requests`.

## Endpoints

### Health Check

Check if the service is running.

**Request**:
```http
GET /health
```

**Response** (200 OK):
```json
{
  "status": "healthy"
}
```

**cURL Example**:
```bash
curl http://localhost:8080/health
```

---

### Upload Receipt

Upload a new receipt image.

**Request**:
```http
POST /api/receipts
Content-Type: multipart/form-data
Authorization: Bearer <api-key>
```

**Form Fields**:
- `image` (required, file): The receipt image file

**Constraints**:
- Maximum file size: 10 MB
- Supported formats: JPEG, PNG, GIF
- Maximum dimensions: 10000 x 10000 pixels

**Response** (201 Created):
```json
{
  "receipt": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "user_id": "user-1",
    "original_filename": "receipt.jpg",
    "storage_path": "./data/receipts/user-1/550e8400-e29b-41d4-a716-446655440000/original.jpg",
    "upload_timestamp": "2025-10-05T10:30:00.123Z",
    "content_type": "image/jpeg",
    "original_width": 2000,
    "original_height": 1500,
    "file_size": 458342
  },
  "message": "Receipt uploaded successfully"
}
```

**Error Responses**:

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | INVALID_INPUT | Missing or invalid form data |
| 400 | INVALID_IMAGE | File is not a valid image |
| 400 | IMAGE_TOO_LARGE | Image exceeds 10 MB limit |
| 400 | UNSUPPORTED_FORMAT | Image format not supported |
| 400 | INVALID_DIMENSIONS | Image dimensions exceed limits |
| 401 | UNAUTHORIZED | Invalid or missing API key |
| 429 | RATE_LIMIT_EXCEEDED | Upload rate limit exceeded |
| 500 | INTERNAL_SERVER_ERROR | Server error |

**cURL Example**:
```bash
curl -X POST http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1" \
  -F "image=@/path/to/receipt.jpg"
```

---

### Get Receipt Metadata

Retrieve metadata for a specific receipt.

**Request**:
```http
GET /api/receipts/{id}
Authorization: Bearer <api-key>
```

**Path Parameters**:
- `id` (required): Receipt UUID

**Response** (200 OK):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "user-1",
  "original_filename": "receipt.jpg",
  "storage_path": "./data/receipts/user-1/550e8400-e29b-41d4-a716-446655440000/original.jpg",
  "upload_timestamp": "2025-10-05T10:30:00.123Z",
  "content_type": "image/jpeg",
  "original_width": 2000,
  "original_height": 1500,
  "file_size": 458342
}
```

**Error Responses**:

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | INVALID_INPUT | Invalid UUID format |
| 401 | UNAUTHORIZED | Invalid or missing API key |
| 403 | UNAUTHORIZED | Receipt belongs to another user |
| 404 | NOT_FOUND | Receipt not found |

**cURL Example**:
```bash
curl http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer test-api-key-user1"
```

---

### Download Receipt Image

Download the receipt image, optionally resized.

**Request**:
```http
GET /api/receipts/{id}/image?width={width}&height={height}
Authorization: Bearer <api-key>
```

**Path Parameters**:
- `id` (required): Receipt UUID

**Query Parameters**:
- `width` (optional, integer): Target width in pixels (1-10000)
- `height` (optional, integer): Target height in pixels (1-10000)

**Behavior**:
- If both `width` and `height` specified: Image is scaled to fit within bounds, maintaining aspect ratio
- If only `width` specified: Height is calculated proportionally
- If only `height` specified: Width is calculated proportionally
- If neither specified: Returns original image

**Response** (200 OK):
- Content-Type: `image/jpeg`, `image/png`, or `image/gif`
- Cache-Control: `public, max-age=31536000`
- ETag: `"{receipt-id}-{width}-{height}"`
- Body: Image binary data

**Error Responses**:

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | INVALID_INPUT | Invalid UUID or dimension parameters |
| 400 | INVALID_DIMENSIONS | Dimensions out of range or both zero |
| 401 | UNAUTHORIZED | Invalid or missing API key |
| 403 | UNAUTHORIZED | Receipt belongs to another user |
| 404 | NOT_FOUND | Receipt not found |
| 429 | RATE_LIMIT_EXCEEDED | Download rate limit exceeded |

**cURL Examples**:
```bash
# Download original image
curl http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image \
  -H "Authorization: Bearer test-api-key-user1" \
  -o original.jpg

# Download resized to 800px width
curl "http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image?width=800" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o resized_800.jpg

# Download resized to 150px width (thumbnail)
curl "http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image?width=150" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o thumbnail.jpg

# Download resized to fit within 1920x1080
curl "http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000/image?width=1920&height=1080" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o large.jpg
```

---

### List User Receipts

List all receipts for the authenticated user.

**Request**:
```http
GET /api/receipts
Authorization: Bearer <api-key>
```

**Response** (200 OK):
```json
{
  "receipts": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "user_id": "user-1",
      "original_filename": "receipt1.jpg",
      "storage_path": "./data/receipts/user-1/550e8400-e29b-41d4-a716-446655440000/original.jpg",
      "upload_timestamp": "2025-10-05T10:30:00.123Z",
      "content_type": "image/jpeg",
      "original_width": 2000,
      "original_height": 1500,
      "file_size": 458342
    },
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "user_id": "user-1",
      "original_filename": "receipt2.jpg",
      "storage_path": "./data/receipts/user-1/660e8400-e29b-41d4-a716-446655440001/original.jpg",
      "upload_timestamp": "2025-10-05T11:00:00.456Z",
      "content_type": "image/jpeg",
      "original_width": 1800,
      "original_height": 1200,
      "file_size": 392140
    }
  ],
  "total": 2
}
```

**Error Responses**:

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 401 | UNAUTHORIZED | Invalid or missing API key |
| 500 | INTERNAL_SERVER_ERROR | Server error |

**cURL Example**:
```bash
curl http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1"
```

---

### Delete Receipt

Delete a receipt and all associated files (original and cached resized versions).

**Request**:
```http
DELETE /api/receipts/{id}
Authorization: Bearer <api-key>
```

**Path Parameters**:
- `id` (required): Receipt UUID

**Response** (204 No Content):
Empty body

**Error Responses**:

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | INVALID_INPUT | Invalid UUID format |
| 401 | UNAUTHORIZED | Invalid or missing API key |
| 403 | UNAUTHORIZED | Receipt belongs to another user |
| 404 | NOT_FOUND | Receipt not found |

**cURL Example**:
```bash
curl -X DELETE http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer test-api-key-user1"
```

---

## Error Response Format

All error responses follow this format:

```json
{
  "error": "Human-readable error message",
  "code": "MACHINE_READABLE_ERROR_CODE"
}
```

### Error Codes Reference

| Code | HTTP Status | Description |
|------|-------------|-------------|
| UNAUTHORIZED | 401 | Authentication failed - invalid or missing API key |
| UNAUTHORIZED | 403 | Authorization failed - user doesn't own the resource |
| NOT_FOUND | 404 | Resource not found |
| INVALID_INPUT | 400 | Invalid request parameters |
| INVALID_IMAGE | 400 | File is not a valid image |
| IMAGE_TOO_LARGE | 400 | Image exceeds maximum size limit (10 MB) |
| INVALID_DIMENSIONS | 400 | Image dimensions invalid or out of range |
| UNSUPPORTED_FORMAT | 400 | Image format not supported (must be JPEG, PNG, or GIF) |
| RATE_LIMIT_EXCEEDED | 429 | Rate limit exceeded |
| STORAGE_FULL | 507 | Storage capacity exceeded |
| INTERNAL_SERVER_ERROR | 500 | Internal server error |

---

## Image Resizing Behavior

### Aspect Ratio Preservation

All resizing operations maintain the original aspect ratio of the image.

**Examples**:

Original: 2000 x 1500 (4:3 ratio)

| Parameters | Result | Explanation |
|------------|--------|-------------|
| width=800 | 800 x 600 | Height calculated: 1500 * (800/2000) = 600 |
| height=600 | 800 x 600 | Width calculated: 2000 * (600/1500) = 800 |
| width=800, height=800 | 800 x 600 | Fits within 800x800, constrained by width |
| width=1920, height=1080 | 1440 x 1080 | Fits within 1920x1080, constrained by height |

### Caching Strategy

Resized images are cached on first request:

1. **First Request**: `GET /image?width=800`
   - Original image loaded
   - Image resized to 800x600
   - Resized version saved to disk
   - Image returned to client
   - Response time: ~200ms

2. **Subsequent Requests**: `GET /image?width=800`
   - Cached resized version loaded
   - Image returned to client
   - Response time: ~50ms

Cached files are stored as: `resized_{width}x{height}.{ext}`

---

## Request/Response Examples

### Complete Upload Workflow

```bash
# 1. Upload receipt
response=$(curl -X POST http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1" \
  -F "image=@receipt.jpg")

# Extract receipt ID
receipt_id=$(echo "$response" | jq -r '.receipt.id')

# 2. Get metadata
curl http://localhost:8080/api/receipts/$receipt_id \
  -H "Authorization: Bearer test-api-key-user1"

# 3. Download original
curl http://localhost:8080/api/receipts/$receipt_id/image \
  -H "Authorization: Bearer test-api-key-user1" \
  -o original.jpg

# 4. Download thumbnail
curl "http://localhost:8080/api/receipts/$receipt_id/image?width=150" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o thumbnail.jpg

# 5. List all receipts
curl http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1"

# 6. Delete receipt
curl -X DELETE http://localhost:8080/api/receipts/$receipt_id \
  -H "Authorization: Bearer test-api-key-user1"
```

### Error Handling Example

```bash
# Try to access another user's receipt
curl http://localhost:8080/api/receipts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer test-api-key-user2"

# Response (403 Forbidden):
{
  "error": "Unauthorized access",
  "code": "UNAUTHORIZED"
}
```

---

## Best Practices

### Authentication
- Always include the Authorization header
- Keep API keys secure and never commit them to version control
- Rotate keys periodically in production

### Image Optimization
- Request appropriate sizes for your use case
- Use width-only or height-only for simple scaling
- Use both dimensions when you need images to fit specific containers

### Error Handling
- Always check HTTP status codes
- Parse error codes for specific error handling
- Implement retry logic for 5xx errors

### Performance
- Cache downloaded images on client side
- Use ETags for conditional requests
- Request thumbnails for list views, full resolution only when needed

### Rate Limiting
- Monitor rate limit headers (if implemented)
- Implement exponential backoff for 429 responses
- Batch operations where possible
