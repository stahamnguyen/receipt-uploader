# Quick Start Guide

Get the Receipt Uploader service running in less than 5 minutes!

## Prerequisites

- Go 1.21+ installed
- Terminal/Command line access

## Option 1: Run Locally (Fastest)

### 1. Build and Run

```bash
# Build the application
go build -o bin/server cmd/server/main.go

# Run the server
./bin/server
```

The server will start on `http://localhost:8080`

You should see output like:
```json
{"time":"...","level":"INFO","msg":"starting receipt uploader service","port":"8080","storage_path":"./data/receipts"}
{"time":"...","level":"INFO","msg":"storage initialized successfully"}
{"time":"...","level":"INFO","msg":"authentication middleware initialized"}
{"time":"...","level":"INFO","msg":"server listening","address":":8080"}
```

### 2. Test the Service

In a new terminal:

```bash
# Check health
curl http://localhost:8080/health

# Expected response:
# {"status":"healthy"}
```

### 3. Upload a Receipt

First, create a test image or use any JPEG/PNG/GIF file you have:

```bash
# Upload (replace 'your-image.jpg' with your image file)
curl -X POST http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1" \
  -F "image=@your-image.jpg"

# You'll get a response with the receipt ID and metadata
```

### 4. Download the Receipt

```bash
# Replace {receipt-id} with the ID from the upload response
curl "http://localhost:8080/api/receipts/{receipt-id}/image?width=800" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o resized.jpg
```

## Option 2: Run with Make

```bash
# Build
make build

# Run
make run

# Or build and run in one command
make build && make run
```

## Option 3: Run with Docker

```bash
# Build Docker image
docker build -t receipt-uploader .

# Run container
docker run -p 8080:8080 receipt-uploader

# Or use Docker Compose
docker-compose up
```

## Testing with the Example Script

We provide a convenient upload script:

```bash
# Make it executable (if not already)
chmod +x examples/upload_receipt.sh

# Upload an image
./examples/upload_receipt.sh your-image.jpg
```

The script will:
- Upload the image
- Display the response
- Show you commands to download the image in different sizes

## Default Test Accounts

The service comes with two pre-configured test users:

| User ID | API Key | Use Case |
|---------|---------|----------|
| user-1 | test-api-key-user1 | Primary testing |
| user-2 | test-api-key-user2 | Multi-user testing |

## Common Commands

### Upload a receipt
```bash
curl -X POST http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1" \
  -F "image=@receipt.jpg"
```

### List your receipts
```bash
curl http://localhost:8080/api/receipts \
  -H "Authorization: Bearer test-api-key-user1"
```

### Get receipt metadata
```bash
curl http://localhost:8080/api/receipts/{receipt-id} \
  -H "Authorization: Bearer test-api-key-user1"
```

### Download original image
```bash
curl http://localhost:8080/api/receipts/{receipt-id}/image \
  -H "Authorization: Bearer test-api-key-user1" \
  -o original.jpg
```

### Download thumbnail (150px wide)
```bash
curl "http://localhost:8080/api/receipts/{receipt-id}/image?width=150" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o thumbnail.jpg
```

### Download medium size (800px wide)
```bash
curl "http://localhost:8080/api/receipts/{receipt-id}/image?width=800" \
  -H "Authorization: Bearer test-api-key-user1" \
  -o medium.jpg
```

### Delete a receipt
```bash
curl -X DELETE http://localhost:8080/api/receipts/{receipt-id} \
  -H "Authorization: Bearer test-api-key-user1"
```

## Stopping the Server

Press `Ctrl+C` in the terminal where the server is running. You'll see:

```
^C
{"time":"...","level":"INFO","msg":"shutting down server..."}
{"time":"...","level":"INFO","msg":"server stopped gracefully"}
```

## Troubleshooting

### Port 8080 already in use?

Run on a different port:
```bash
PORT=3000 ./bin/server
```

### Can't find test images?

Create a simple test image or download one:
```bash
# On macOS, you can use any screenshot (Cmd+Shift+4)
# Or use any .jpg, .png, or .gif file you have
```

### "command not found: go"

Make sure Go is installed:
```bash
go version
```

If not installed, visit: https://go.dev/dl/

### Permission denied

Make the binary executable:
```bash
chmod +x bin/server
```

## Next Steps

- Read [README.md](README.md) for complete documentation
- Check [API.md](API.md) for detailed API specifications
- Review [ARCHITECTURE.md](ARCHITECTURE.md) to understand the system design
- Run tests with `make test`
- Try Docker deployment with `docker-compose up`

## Configuration

Default configuration works out of the box. To customize:

1. Copy the example config:
```bash
cp config.example.json config.json
```

2. Edit `config.json` to your preferences

3. Run with config:
```bash
./bin/server -config config.json
```

Or use environment variables:
```bash
PORT=3000 LOG_LEVEL=debug ./bin/server
```

## Data Storage

By default, data is stored in:
- `./data/receipts/` - Uploaded images and metadata
- `./data/users/` - User authentication data
- `./logs/` - Application logs (if configured)

All data persists between restarts.

## Support

Having issues? Check:
1. Server logs in the terminal
2. README.md troubleshooting section
3. API.md for correct request formats

Enjoy using the Receipt Uploader! 📸
