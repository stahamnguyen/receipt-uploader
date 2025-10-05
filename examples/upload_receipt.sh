#!/bin/bash

# Example script to upload a receipt image

# Configuration
API_URL="http://localhost:8080"
API_KEY="test-api-key-user1"
IMAGE_FILE="${1:-example_receipt.jpg}"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "Uploading receipt: $IMAGE_FILE"

# Check if file exists
if [ ! -f "$IMAGE_FILE" ]; then
    echo -e "${RED}Error: File '$IMAGE_FILE' not found${NC}"
    echo "Usage: $0 <image_file>"
    exit 1
fi

# Upload the receipt
response=$(curl -s -w "\n%{http_code}" -X POST "$API_URL/api/receipts" \
    -H "Authorization: Bearer $API_KEY" \
    -F "image=@$IMAGE_FILE")

# Extract status code and body
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

# Check response
if [ "$http_code" -eq 201 ]; then
    echo -e "${GREEN}✓ Upload successful!${NC}"
    echo ""
    echo "Response:"
    echo "$body" | jq '.' 2>/dev/null || echo "$body"

    # Extract receipt ID
    receipt_id=$(echo "$body" | jq -r '.receipt.id' 2>/dev/null)

    if [ -n "$receipt_id" ] && [ "$receipt_id" != "null" ]; then
        echo ""
        echo "Receipt ID: $receipt_id"
        echo ""
        echo "You can now:"
        echo "  • Get metadata: curl '$API_URL/api/receipts/$receipt_id' -H 'Authorization: Bearer $API_KEY'"
        echo "  • Download original: curl '$API_URL/api/receipts/$receipt_id/image' -H 'Authorization: Bearer $API_KEY' -o original.jpg"
        echo "  • Download resized: curl '$API_URL/api/receipts/$receipt_id/image?width=800' -H 'Authorization: Bearer $API_KEY' -o resized.jpg"
    fi
else
    echo -e "${RED}✗ Upload failed with status code: $http_code${NC}"
    echo "$body" | jq '.' 2>/dev/null || echo "$body"
    exit 1
fi
