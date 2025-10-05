# Architecture Documentation

## System Overview

The Receipt Uploader is a REST API service built with Go that provides image upload, storage, and on-demand resizing capabilities. The system follows a layered architecture with clear separation of concerns.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                        HTTP Clients                          │
└───────────────────────┬─────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                    HTTP Server (Gorilla Mux)                 │
└───────────────────────┬─────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                    Middleware Layer                          │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐        │
│  │   Recovery   │ │   Logging    │ │     CORS     │        │
│  └──────────────┘ └──────────────┘ └──────────────┘        │
│  ┌──────────────┐ ┌──────────────┐                         │
│  │     Auth     │ │ Rate Limit   │                         │
│  └──────────────┘ └──────────────┘                         │
└───────────────────────┬─────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                     Handler Layer                            │
│    (HTTP Request/Response Processing)                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Upload │ Get │ GetImage │ List │ Delete │ Health   │   │
│  └──────────────────────────────────────────────────────┘   │
└───────────────────────┬─────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                    Service Layer                             │
│               (Business Logic)                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │             Receipt Service                          │   │
│  │  • Upload validation & processing                    │   │
│  │  • Ownership verification                            │   │
│  │  • Image resizing orchestration                      │   │
│  │  • Cache management                                  │   │
│  └──────────────────────────────────────────────────────┘   │
└────┬──────────────────────────┬─────────────────────────────┘
     │                          │
     ▼                          ▼
┌─────────────────┐    ┌──────────────────┐
│ Storage Layer   │    │  Image Utilities │
│ (File System)   │    │  (Processing)    │
│                 │    │                  │
│ • Save/Load     │    │ • Validate       │
│ • Metadata      │    │ • Resize         │
│ • Organize      │    │ • Encode/Decode  │
└─────────────────┘    └──────────────────┘
         │
         ▼
┌─────────────────────────────────────────┐
│        File System Storage              │
│  data/receipts/{userID}/{receiptID}/    │
│    ├── original.{ext}                   │
│    ├── metadata.json                    │
│    └── resized_{W}x{H}.{ext}           │
└─────────────────────────────────────────┘
```

## Component Details

### 1. HTTP Server Layer

**Technology**: Gorilla Mux router

**Responsibilities**:
- Route incoming HTTP requests
- Apply middleware chain
- Delegate to appropriate handlers

**Key Features**:
- RESTful routing with path variables
- HTTP method-based routing
- Middleware composition

### 2. Middleware Layer

#### Recovery Middleware
- Catches panics from downstream handlers
- Logs error with stack trace
- Returns 500 error to client
- Prevents server crashes

#### Logging Middleware
- Logs all incoming requests with request ID
- Logs response status, size, and duration
- Structured JSON logging using slog
- Request ID for distributed tracing

#### Authentication Middleware
- Validates Bearer token from Authorization header
- Loads user from token
- Injects user ID into request context
- Returns 401 for invalid/missing tokens

#### Rate Limiting Middleware
- Tracks requests per user
- Implements sliding window algorithm
- Separate limits for uploads and downloads
- Returns 429 when limit exceeded
- Automatic cleanup of old entries

#### CORS Middleware
- Handles cross-origin requests
- Configures allowed origins, methods, headers
- Handles OPTIONS preflight requests

### 3. Handler Layer

**File**: `internal/handler/receipt.go`

**Responsibilities**:
- Parse HTTP requests
- Validate input parameters
- Call service layer methods
- Format responses
- Map errors to HTTP status codes

**Handlers**:

#### Upload Handler
1. Extract user ID from context
2. Parse multipart form
3. Read uploaded file
4. Call service to process upload
5. Return receipt metadata

#### Get Handler
1. Extract receipt ID from URL
2. Validate UUID format
3. Call service to load metadata
4. Return receipt data

#### GetImage Handler
1. Extract receipt ID and dimensions
2. Validate parameters
3. Call service to get image
4. Set cache headers
5. Stream image to response

#### List Handler
1. Get user ID from context
2. Call service to list receipts
3. Return array of receipts

#### Delete Handler
1. Extract receipt ID
2. Validate ownership
3. Call service to delete
4. Return 204 No Content

### 4. Service Layer

**File**: `internal/service/receipt_service.go`

**Responsibilities**:
- Implement business logic
- Coordinate between layers
- Handle transactions
- Manage caching strategy
- Ensure data consistency

**Key Operations**:

#### UploadReceipt
```
1. Validate image (size, format, dimensions)
2. Generate unique receipt ID (UUID)
3. Create receipt metadata
4. Save image and metadata to storage
5. Handle errors with cleanup
6. Return receipt object
```

#### GetReceiptImage
```
1. Load receipt metadata
2. Verify ownership
3. Check if resized version exists in cache
4. If cached: return cached image
5. If not cached:
   a. Load original image
   b. Resize image
   c. Save to cache
   d. Return resized image
```

### 5. Storage Layer

**File**: `internal/storage/filesystem.go`

**Technology**: Go standard library (os, io)

**Directory Structure**:
```
data/receipts/
  └── {userID}/
      └── {receiptID}/
          ├── original.{ext}           # Original uploaded image
          ├── metadata.json            # Receipt metadata
          ├── resized_800x0.jpg       # Cached resize (800px width)
          ├── resized_150x0.jpg       # Cached resize (150px width)
          └── resized_1920x0.jpg      # Cached resize (1920px width)
```

**Key Features**:
- Thread-safe operations using mutexes
- Atomic saves (cleanup on failure)
- Efficient metadata storage (JSON)
- Organized by user and receipt ID
- Easy to backup and maintain

**Operations**:
- `Save()`: Store image and metadata
- `Load()`: Retrieve metadata
- `LoadImage()`: Read original image file
- `LoadResizedImage()`: Read cached resized image
- `SaveResized()`: Cache a resized image
- `Delete()`: Remove receipt and all files
- `Exists()`: Check if receipt exists
- `ListUserReceipts()`: Get all receipts for a user

### 6. Image Processing

**File**: `pkg/imageutil/processor.go`

**Technology**: Go standard library + golang.org/x/image

**Responsibilities**:
- Validate image files
- Decode images
- Resize images
- Encode images
- Detect image formats

**Validation**:
1. Check file size (max 10MB)
2. Detect format from magic numbers
3. Decode image to verify validity
4. Check dimensions (max 10000x10000)

**Resizing Algorithm**:
1. Calculate target dimensions maintaining aspect ratio
2. Use Catmull-Rom resampling (high quality)
3. Encode with appropriate quality settings
4. JPEG: 85% quality
5. PNG: lossless compression

**Supported Formats**:
- JPEG (.jpg, .jpeg)
- PNG (.png)
- GIF (.gif)

## Data Flow

### Upload Flow

```
Client
  │
  │ POST /api/receipts with image file
  ▼
Middleware Chain
  │ 1. Recovery
  │ 2. Logging (log request)
  │ 3. CORS
  │ 4. Auth (validate token, inject user ID)
  │ 5. Rate Limit (check upload limit)
  ▼
Upload Handler
  │ 1. Parse multipart form
  │ 2. Extract file
  │ 3. Read file data
  ▼
Receipt Service
  │ 1. Validate image
  │ 2. Generate receipt ID
  │ 3. Create metadata
  ▼
Storage Layer
  │ 1. Create directory structure
  │ 2. Save original image
  │ 3. Save metadata JSON
  ▼
Response
  │ Return receipt metadata (201 Created)
  ▼
Client
```

### Download with Resize Flow

```
Client
  │
  │ GET /api/receipts/{id}/image?width=800
  ▼
Middleware Chain
  │ 1. Recovery
  │ 2. Logging
  │ 3. CORS
  │ 4. Auth
  │ 5. Rate Limit (check download limit)
  ▼
GetImage Handler
  │ 1. Extract receipt ID
  │ 2. Parse dimensions
  │ 3. Validate parameters
  ▼
Receipt Service
  │ 1. Load metadata
  │ 2. Verify ownership
  │ 3. Check cache for resized_800x0.jpg
  ├─ Cache Hit ────────────────┐
  │                             │
  │ 4. Cache Miss               │
  │ 5. Load original            │
  │ 6. Decode image             │
  │ 7. Resize (800x600)         │
  │ 8. Encode to JPEG           │
  │ 9. Save to cache            │
  │                             │
  └─────────────────────────────┘
  │ 10. Return image data
  ▼
GetImage Handler
  │ 1. Set Content-Type
  │ 2. Set cache headers
  │ 3. Stream to response
  ▼
Client
```

## Design Decisions

### 1. Why File System Storage?

**Pros**:
- Simple to implement and understand
- No database dependency
- Easy to backup (just copy directory)
- Efficient for large files
- Natural fit for image storage
- Easy to scale with network file systems

**Cons**:
- Not suitable for distributed systems (without NFS/similar)
- Limited query capabilities
- No built-in transactions

**Decision**: For this use case, file system storage is ideal. Images are binary data best stored as files, and metadata is simple enough for JSON.

### 2. Why Lazy Resizing with Caching?

**Alternative 1**: Pre-generate all sizes on upload
- Wastes storage for unused sizes
- Slows down upload process
- Unknown which sizes will be needed

**Alternative 2**: Always resize on-demand
- Slower response times
- Redundant processing
- Higher CPU usage

**Decision**: Lazy resize + caching provides the best balance:
- Fast uploads (no processing)
- Fast downloads (cached sizes)
- Efficient storage (only store what's needed)
- Good user experience

### 3. Why Gorilla Mux?

**Alternatives**:
- Standard library http.ServeMux (limited features)
- Gin (more complex)
- Echo (different philosophy)

**Decision**: Gorilla Mux provides:
- Clean RESTful routing
- Path variables
- Method-based routing
- Well-tested and stable
- Good balance of features and simplicity

### 4. Why Token-Based Auth?

**Alternatives**:
- Session-based (requires session storage)
- OAuth (overly complex for this use case)
- mTLS (certificate management complexity)

**Decision**: Simple API key authentication:
- Stateless
- Easy to implement and use
- Suitable for API services
- Can be upgraded to JWT if needed

## Scalability Considerations

### Current Architecture

- **Single Server**: Application runs on one instance
- **Local File System**: Files stored on local disk
- **In-Memory Rate Limiting**: Rate limits tracked in memory

### Scaling Strategies

#### Horizontal Scaling

To scale horizontally:

1. **Shared Storage**:
   - Replace local file system with NFS, S3, or similar
   - Minimal code changes (interface already abstracts storage)

2. **Distributed Rate Limiting**:
   - Replace in-memory tracking with Redis
   - Shared state across instances

3. **Load Balancer**:
   - Add load balancer (nginx, HAProxy)
   - Distribute requests across instances

#### Vertical Scaling

To scale vertically:

1. **Increase Resources**: More CPU, memory, disk
2. **Optimize Image Processing**: Use hardware acceleration
3. **Add Caching Layer**: Redis for metadata

### Performance Optimizations Implemented

1. **Concurrent Requests**: Go's goroutines handle concurrent requests efficiently
2. **Streaming**: Large images are streamed, not loaded entirely into memory
3. **Caching**: Resized images are cached to avoid reprocessing
4. **Efficient Storage**: Images organized by user for fast lookups
5. **Connection Pooling**: HTTP server reuses connections

## Security Architecture

### Authentication Flow

```
Request with Bearer token
  │
  ▼
Extract token from header
  │
  ▼
Look up user by API key
  │
  ├─ Found ──────► Inject user ID in context ──► Continue
  │
  └─ Not Found ──► Return 401 Unauthorized
```

### Authorization

- All receipt operations verify ownership
- Users can only access their own receipts
- Implemented at service layer (defense in depth)

### Input Validation

1. **File Type**: Magic number validation (not extension)
2. **File Size**: Enforced before processing
3. **Dimensions**: Validated to prevent DoS
4. **UUIDs**: Validated format before lookup
5. **Parameters**: Type and range validation

### Rate Limiting

- Prevents abuse
- Separate limits for different operations
- User-based (not IP-based) for authenticated API
- Sliding window algorithm for accuracy

## Error Handling Strategy

### Error Types

1. **Client Errors (4xx)**:
   - Invalid input
   - Authentication failures
   - Not found
   - Rate limit exceeded

2. **Server Errors (5xx)**:
   - Storage failures
   - Unexpected panics
   - Processing errors

### Error Propagation

```
Storage Layer
  │ Return Go error with context
  ▼
Service Layer
  │ Wrap error with additional context
  │ Return domain-specific error
  ▼
Handler Layer
  │ Map error to HTTP status
  │ Format error response
  │ Log if server error
  ▼
Client
  │ Receive JSON error with code
```

### Error Logging

- All errors logged with context
- Request ID for tracing
- Stack traces for panics
- Different log levels for different errors

## Testing Strategy

### Unit Tests

- Test individual functions in isolation
- Mock dependencies
- Table-driven tests for multiple scenarios
- Focus on edge cases

### Integration Tests

- Test component interactions
- Use temporary file systems for storage tests
- Verify full workflows

### Test Coverage

Current coverage targets:
- Storage layer: 100%
- Image utilities: 100%
- Validators: 100%
- Service layer: (can be added)
- Handlers: (can be added with httptest)

## Future Enhancements

### Potential Improvements

1. **Database Integration**:
   - Store metadata in PostgreSQL/MySQL
   - Keep images in file system or S3
   - Better query capabilities

2. **S3 Storage**:
   - Replace file system with S3
   - Better for cloud deployments
   - Built-in redundancy

3. **Image Optimization**:
   - WebP format support
   - Automatic format selection based on browser
   - Progressive JPEG encoding

4. **Advanced Caching**:
   - CDN integration
   - Redis for metadata caching
   - Predictive pre-caching

5. **Monitoring**:
   - Prometheus metrics
   - Grafana dashboards
   - Alert rules

6. **OCR Integration**:
   - Extract text from receipts
   - Store extracted data
   - Search capabilities

7. **Thumbnails**:
   - Generate thumbnails on upload
   - Preview images in list endpoints

## Conclusion

This architecture provides:
- ✅ Clean separation of concerns
- ✅ Testable components
- ✅ Scalable design
- ✅ Production-ready features
- ✅ Security best practices
- ✅ Efficient resource usage

The modular design allows for easy extension and modification while maintaining code quality and reliability.
